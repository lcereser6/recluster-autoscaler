/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package recluster

import (
	"fmt"

	apiv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/autoscaler/cluster-autoscaler/cloudprovider"
	"k8s.io/autoscaler/cluster-autoscaler/config"
	"k8s.io/autoscaler/cluster-autoscaler/utils/gpu"
	"k8s.io/klog/v2"
	schedulerframework "k8s.io/kubernetes/pkg/scheduler/framework"
)

// ReclusterNodeGroup implements cloudprovider.NodeGroup interface.
// Each RcNode is its own nodegroup since each represents a unique physical machine.
type ReclusterNodeGroup struct {
	// rcNode is the underlying RcNode custom resource
	rcNode *RcNode
	// manager handles RcNode CR operations
	manager *RcNodeManager
	// autoscalingOptions contains autoscaling configuration
	autoscalingOptions *config.AutoscalingOptions
}

// NewReclusterNodeGroup creates a new ReclusterNodeGroup.
func NewReclusterNodeGroup(rcNode *RcNode, manager *RcNodeManager, opts *config.AutoscalingOptions) *ReclusterNodeGroup {
	return &ReclusterNodeGroup{
		rcNode:             rcNode,
		manager:            manager,
		autoscalingOptions: opts,
	}
}

// MaxSize returns the maximum allowed size of the node group.
// For RcNodes, each node is unique, so max size is always 1.
func (ng *ReclusterNodeGroup) MaxSize() int {
	return 1
}

// MinSize returns the minimum size of the node group.
// Since nodes can be powered off, min size is 0.
func (ng *ReclusterNodeGroup) MinSize() int {
	return 0
}

// TargetSize returns the current target size of the node group.
// Returns 1 if the node is online or booting, 0 if offline or shutting down.
func (ng *ReclusterNodeGroup) TargetSize() (int, error) {
	switch ng.rcNode.Spec.DesiredPhase {
	case NodePhaseOnline, NodePhaseBooting:
		return 1, nil
	default:
		return 0, nil
	}
}

// IncreaseSize increases the size of the node group.
// For RcNodes, this means setting the desiredPhase to Online.
func (ng *ReclusterNodeGroup) IncreaseSize(delta int) error {
	if delta <= 0 {
		return fmt.Errorf("delta must be positive, got %d", delta)
	}

	targetSize, err := ng.TargetSize()
	if err != nil {
		return err
	}

	if targetSize+delta > ng.MaxSize() {
		return fmt.Errorf("size increase too large: current %d, delta %d, max %d",
			targetSize, delta, ng.MaxSize())
	}

	klog.V(2).Infof("Increasing size of RcNode %s: setting desiredPhase to Online", ng.rcNode.Name)
	return ng.manager.SetDesiredPhase(ng.rcNode.Name, NodePhaseOnline)
}

// DeleteNodes deletes nodes from the group.
// For RcNodes, this means setting the desiredPhase to Offline.
func (ng *ReclusterNodeGroup) DeleteNodes(nodes []*apiv1.Node) error {
	for _, node := range nodes {
		// Verify the node belongs to this node group
		expectedID := fmt.Sprintf("recluster://%s", ng.rcNode.Name)
		if node.Spec.ProviderID != expectedID {
			klog.Warningf("Node %s (provider ID: %s) does not match RcNode %s",
				node.Name, node.Spec.ProviderID, ng.rcNode.Name)
			continue
		}

		klog.V(2).Infof("Deleting node %s from RcNode %s: setting desiredPhase to Offline",
			node.Name, ng.rcNode.Name)

		if err := ng.manager.SetDesiredPhase(ng.rcNode.Name, NodePhaseOffline); err != nil {
			return fmt.Errorf("failed to set RcNode %s to Offline: %v", ng.rcNode.Name, err)
		}
	}
	return nil
}

// DecreaseTargetSize decreases the target size of the node group.
// This is called when there are unregistered nodes in the group.
func (ng *ReclusterNodeGroup) DecreaseTargetSize(delta int) error {
	if delta >= 0 {
		return fmt.Errorf("delta must be negative, got %d", delta)
	}

	targetSize, err := ng.TargetSize()
	if err != nil {
		return err
	}

	newSize := targetSize + delta
	if newSize < 0 {
		return fmt.Errorf("size decrease too large: current %d, delta %d", targetSize, delta)
	}

	if newSize == 0 {
		klog.V(2).Infof("Decreasing size of RcNode %s to 0: setting desiredPhase to Offline", ng.rcNode.Name)
		return ng.manager.SetDesiredPhase(ng.rcNode.Name, NodePhaseOffline)
	}

	return nil
}

// Id returns the unique identifier of the node group.
// The provider ID format is "recluster://<rcnode-name>".
func (ng *ReclusterNodeGroup) Id() string {
	return ng.rcNode.Name
}

// Debug returns a debug string for the node group.
func (ng *ReclusterNodeGroup) Debug() string {
	targetSize, _ := ng.TargetSize()
	return fmt.Sprintf("ReclusterNodeGroup{name=%s, targetSize=%d, desiredPhase=%s, currentPhase=%s}",
		ng.rcNode.Name, targetSize, ng.rcNode.Spec.DesiredPhase, ng.rcNode.Status.CurrentPhase)
}

// Nodes returns a list of all nodes that belong to this node group.
// The returned instances contain the provider ID and status.
func (ng *ReclusterNodeGroup) Nodes() ([]cloudprovider.Instance, error) {
	instances := make([]cloudprovider.Instance, 0)

	// Only return an instance if the node is online or booting
	switch ng.rcNode.Status.CurrentPhase {
	case NodePhaseOnline, NodePhaseBooting:
		instance := cloudprovider.Instance{
			Id: fmt.Sprintf("recluster://%s", ng.rcNode.Name),
			Status: &cloudprovider.InstanceStatus{
				State: ng.getInstanceState(),
			},
		}
		instances = append(instances, instance)
	}

	return instances, nil
}

// getInstanceState maps RcNode phase to cloudprovider.InstanceState.
func (ng *ReclusterNodeGroup) getInstanceState() cloudprovider.InstanceState {
	switch ng.rcNode.Status.CurrentPhase {
	case NodePhaseOnline:
		return cloudprovider.InstanceRunning
	case NodePhaseBooting:
		return cloudprovider.InstanceCreating
	case NodePhaseShuttingDown:
		return cloudprovider.InstanceDeleting
	case NodePhaseError:
		return cloudprovider.InstanceRunning // Treat error as running to avoid repeated scale-up attempts
	default:
		return cloudprovider.InstanceDeleting
	}
}

// TemplateNodeInfo returns a node template for this node group.
// This is used by the autoscaler to simulate scheduling.
func (ng *ReclusterNodeGroup) TemplateNodeInfo() (*schedulerframework.NodeInfo, error) {
	node := ng.buildNodeTemplate()
	nodeInfo := schedulerframework.NewNodeInfo(cloudprovider.BuildKubeProxy(ng.Id()))
	nodeInfo.SetNode(node)
	return nodeInfo, nil
}

// buildNodeTemplate creates a Kubernetes Node object from RcNode spec.
func (ng *ReclusterNodeGroup) buildNodeTemplate() *apiv1.Node {
	rcNode := ng.rcNode

	// Build allocatable resources from the Resources spec
	allocatable := apiv1.ResourceList{}
	for key, qty := range rcNode.Spec.Resources.Allocatable {
		allocatable[apiv1.ResourceName(key)] = qty
	}

	// Ensure we have CPU, Memory, and Pods set
	if _, ok := allocatable[apiv1.ResourceCPU]; !ok {
		allocatable[apiv1.ResourceCPU] = resource.MustParse("1")
	}
	if _, ok := allocatable[apiv1.ResourceMemory]; !ok {
		allocatable[apiv1.ResourceMemory] = resource.MustParse("1Gi")
	}
	if _, ok := allocatable[apiv1.ResourcePods]; !ok {
		allocatable[apiv1.ResourcePods] = resource.MustParse("110")
	}

	// Build capacity (allocatable + reserved)
	capacity := apiv1.ResourceList{}
	for key, qty := range allocatable {
		cap := qty.DeepCopy()
		if reserved, ok := rcNode.Spec.Resources.Reserved[string(key)]; ok {
			cap.Add(reserved)
		}
		capacity[key] = cap
	}

	// Build labels
	labels := map[string]string{
		"kubernetes.io/os":                 "linux",
		"kubernetes.io/arch":               ng.getFeatureValueOrDefault("compute.architecture", "amd64"),
		"node.kubernetes.io/instance-type": ng.getFeatureValueOrDefault("compute.model", "unknown"),
	}

	// Add labels from the RcNode spec
	for k, v := range rcNode.Spec.Labels {
		labels[k] = v
	}

	// Build taints
	taints := []apiv1.Taint{}
	for _, taintStr := range rcNode.Spec.Taints {
		if taint, err := parseTaint(taintStr); err == nil {
			taints = append(taints, taint)
		}
	}

	// Add startup taint for nodes that are not yet ready
	// Startup taint is handled by the controller

	node := &apiv1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name:   rcNode.Name,
			Labels: labels,
		},
		Spec: apiv1.NodeSpec{
			ProviderID: fmt.Sprintf("recluster://%s", rcNode.Name),
			Taints:     taints,
		},
		Status: apiv1.NodeStatus{
			Allocatable: allocatable,
			Capacity:    capacity,
			Conditions:  cloudprovider.BuildReadyConditions(),
		},
	}

	return node
}

// getFeatureValueOrDefault returns the feature value or a default if not found
func (ng *ReclusterNodeGroup) getFeatureValueOrDefault(name, defaultValue string) string {
	if val := ng.rcNode.GetFeatureValue(name); val != "" {
		return val
	}
	return defaultValue
}

// parseTaint parses a taint string in the format "key=value:effect" or "key:effect".
func parseTaint(taintStr string) (apiv1.Taint, error) {
	// Simple implementation - in production, use proper parsing
	return apiv1.Taint{
		Key:    taintStr,
		Effect: apiv1.TaintEffectNoSchedule,
	}, nil
}

// Exist checks if the node group actually exists.
func (ng *ReclusterNodeGroup) Exist() bool {
	return true
}

// Create creates the node group.
// Not applicable for recluster since node groups are defined by RcNode CRs.
func (ng *ReclusterNodeGroup) Create() (cloudprovider.NodeGroup, error) {
	return nil, cloudprovider.ErrNotImplemented
}

// Delete deletes the node group.
// Not applicable for recluster since node groups are defined by RcNode CRs.
func (ng *ReclusterNodeGroup) Delete() error {
	return cloudprovider.ErrNotImplemented
}

// Autoprovisioned returns true if the node group is autoprovisioned.
// RcNodes are not autoprovisioned - they represent existing physical machines.
func (ng *ReclusterNodeGroup) Autoprovisioned() bool {
	return false
}

// GetOptions returns the options for the node group.
func (ng *ReclusterNodeGroup) GetOptions(defaults config.NodeGroupAutoscalingOptions) (*config.NodeGroupAutoscalingOptions, error) {
	return &defaults, nil
}

// AtomicIncreaseSize is not implemented for recluster.
func (ng *ReclusterNodeGroup) AtomicIncreaseSize(delta int) error {
	return cloudprovider.ErrNotImplemented
}

// Ensure ReclusterNodeGroup implements the NodeGroup interface
var _ cloudprovider.NodeGroup = (*ReclusterNodeGroup)(nil)

// HasInstance returns whether a given node has a corresponding instance group in this cloud provider.
func (ng *ReclusterNodeGroup) HasInstance(node *apiv1.Node) (bool, error) {
	return node.Spec.ProviderID == fmt.Sprintf("recluster://%s", ng.rcNode.Name), nil
}

// GetGpuConfig returns the GPU configuration for the node group.
func (ng *ReclusterNodeGroup) GetGpuConfig() *cloudprovider.GpuConfig {
	// Check if node has GPU features
	if gpuCount := ng.rcNode.GetFeatureValue("accelerator.gpu.count"); gpuCount != "" {
		gpuType := ng.rcNode.GetFeatureValue("accelerator.gpu.type")
		if gpuType == "" {
			gpuType = "nvidia.com/gpu"
		}
		return &cloudprovider.GpuConfig{
			Label: gpu.DefaultGPUType,
			Type:  gpuType,
		}
	}
	return nil
}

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
	"os"
	"strings"

	apiv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/autoscaler/cluster-autoscaler/cloudprovider"
	"k8s.io/autoscaler/cluster-autoscaler/config"
	"k8s.io/autoscaler/cluster-autoscaler/utils/errors"
	"k8s.io/autoscaler/cluster-autoscaler/utils/gpu"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/informers"
	kubeclient "k8s.io/client-go/kubernetes"
	listersv1 "k8s.io/client-go/listers/core/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog/v2"
)

// ReclusterCloudProvider implements CloudProvider interface for recluster
type ReclusterCloudProvider struct {
	nodeGroups      []*ReclusterNodeGroup
	resourceLimiter *cloudprovider.ResourceLimiter
	kubeClient      kubeclient.Interface
	dynamicClient   dynamic.Interface
	allNodesLister  listersv1.NodeLister
	rcNodeManager   *RcNodeManager
	autoscalingOpts *config.AutoscalingOptions
}

// RcNodeGVR is the GroupVersionResource for RcNode custom resources
var RcNodeGVR = schema.GroupVersionResource{
	Group:    "recluster.io",
	Version:  "v1",
	Resource: "rcnodes",
}

// Name returns name of the cloud provider.
func (r *ReclusterCloudProvider) Name() string {
	return ProviderName
}

// NodeGroups returns all node groups configured for this cloud provider.
// In recluster, each RcNode is its own node group with max size 1.
func (r *ReclusterCloudProvider) NodeGroups() []cloudprovider.NodeGroup {
	result := make([]cloudprovider.NodeGroup, 0, len(r.nodeGroups))
	for _, nodegroup := range r.nodeGroups {
		result = append(result, nodegroup)
	}
	return result
}

// NodeGroupForNode returns the node group for the given node.
func (r *ReclusterCloudProvider) NodeGroupForNode(node *apiv1.Node) (cloudprovider.NodeGroup, error) {
	// Skip nodes that are not managed by recluster cloud provider.
	if !strings.HasPrefix(node.Spec.ProviderID, ProviderName) {
		klog.V(2).Infof("ignoring node '%s' because it is not managed by recluster (providerID: %s)", node.GetName(), node.Spec.ProviderID)
		return nil, nil
	}

	// In recluster, the node name should match the RcNode name
	rcNodeName := getRcNodeNameFromProviderID(node.Spec.ProviderID)

	for _, nodeGroup := range r.nodeGroups {
		if nodeGroup.rcNode.Name == rcNodeName {
			klog.V(5).Infof("found nodegroup '%s' for node '%s'", nodeGroup.Id(), node.GetName())
			return nodeGroup, nil
		}
	}

	klog.V(2).Infof("no nodegroup found for node '%s' with rcNodeName '%s'", node.GetName(), rcNodeName)
	return nil, nil
}

// HasInstance returns whether a given node has a corresponding instance in this cloud provider.
// For recluster, this checks if the corresponding RcNode exists and is Online.
func (r *ReclusterCloudProvider) HasInstance(node *apiv1.Node) (bool, error) {
	if !strings.HasPrefix(node.Spec.ProviderID, ProviderName) {
		return false, nil
	}

	rcNodeName := getRcNodeNameFromProviderID(node.Spec.ProviderID)
	rcNode, err := r.rcNodeManager.GetRcNode(rcNodeName)
	if err != nil {
		return false, nil
	}

	// Node has an instance if RcNode exists and is in Online phase
	return rcNode != nil && rcNode.Status.CurrentPhase == NodePhaseOnline, nil
}

// Pricing returns pricing model for this cloud provider or error if not available.
func (r *ReclusterCloudProvider) Pricing() (cloudprovider.PricingModel, errors.AutoscalerError) {
	return nil, cloudprovider.ErrNotImplemented
}

// GetAvailableMachineTypes get all machine types that can be requested from the cloud provider.
func (r *ReclusterCloudProvider) GetAvailableMachineTypes() ([]string, error) {
	return []string{}, cloudprovider.ErrNotImplemented
}

// NewNodeGroup builds a theoretical node group based on the node definition provided.
func (r *ReclusterCloudProvider) NewNodeGroup(machineType string, labels map[string]string, systemLabels map[string]string,
	taints []apiv1.Taint,
	extraResources map[string]resource.Quantity) (cloudprovider.NodeGroup, error) {
	return nil, cloudprovider.ErrNotImplemented
}

// GetResourceLimiter returns struct containing limits (max, min) for resources (cores, memory etc.).
func (r *ReclusterCloudProvider) GetResourceLimiter() (*cloudprovider.ResourceLimiter, error) {
	return r.resourceLimiter, nil
}

// GPULabel returns the label added to nodes with GPU resource.
func (r *ReclusterCloudProvider) GPULabel() string {
	return ""
}

// GetAvailableGPUTypes return all available GPU types cloud provider supports.
func (r *ReclusterCloudProvider) GetAvailableGPUTypes() map[string]struct{} {
	return map[string]struct{}{}
}

// GetNodeGpuConfig returns the label, type and resource name for the GPU added to node.
func (r *ReclusterCloudProvider) GetNodeGpuConfig(node *apiv1.Node) *cloudprovider.GpuConfig {
	return gpu.GetNodeGPUFromCloudProvider(r, node)
}

// Refresh is called before every main loop and can be used to dynamically update cloud provider state.
// This refreshes the list of RcNodes and updates node groups accordingly.
func (r *ReclusterCloudProvider) Refresh() error {
	klog.V(4).Info("Refreshing recluster cloud provider state")

	// Get all RcNodes from the cluster
	rcNodes, err := r.rcNodeManager.ListRcNodes()
	if err != nil {
		klog.ErrorS(err, "failed to list RcNodes")
		return err
	}

	klog.Infof("Found %d RcNodes in the cluster", len(rcNodes))
	for _, rcNode := range rcNodes {
		klog.V(2).Infof("  - RcNode '%s': desiredPhase=%s, currentPhase=%s",
			rcNode.Name, rcNode.Spec.DesiredPhase, rcNode.Status.CurrentPhase)
	}

	// Update or create node groups for each RcNode
	existingGroups := make(map[string]*ReclusterNodeGroup)
	for _, ng := range r.nodeGroups {
		existingGroups[ng.rcNode.Name] = ng
	}

	var updatedGroups []*ReclusterNodeGroup
	for _, rcNode := range rcNodes {
		if ng, exists := existingGroups[rcNode.Name]; exists {
			// Update existing node group
			ng.rcNode = rcNode
			updatedGroups = append(updatedGroups, ng)
		} else {
			// Create new node group for this RcNode
			newNg := NewReclusterNodeGroup(rcNode, r.rcNodeManager, r.autoscalingOpts)
			updatedGroups = append(updatedGroups, newNg)
			klog.V(3).Infof("Created new node group for RcNode '%s'", rcNode.Name)
		}
	}

	r.nodeGroups = updatedGroups
	klog.V(4).Infof("Refresh complete: %d node groups", len(r.nodeGroups))
	return nil
}

// Cleanup cleans up all resources before the cloud provider is removed.
func (r *ReclusterCloudProvider) Cleanup() error {
	klog.V(2).Info("Cleaning up recluster cloud provider")
	// We don't delete the nodes on cleanup as they are physical machines
	// managed by the recluster controller
	return nil
}

// BuildRecluster builds the recluster cloud provider.
func BuildRecluster(opts config.AutoscalingOptions,
	do cloudprovider.NodeGroupDiscoveryOptions,
	rl *cloudprovider.ResourceLimiter,
	informerFactory informers.SharedInformerFactory) cloudprovider.CloudProvider {

	var restConfig *rest.Config
	var err error

	if os.Getenv("RECLUSTER_PROVIDER_MODE") == "local" {
		// Load kubeconfig for local development
		apiConfig, err := clientcmd.NewDefaultClientConfigLoadingRules().Load()
		if err != nil {
			klog.Fatal(err)
		}

		restConfig, err = clientcmd.NewDefaultClientConfig(*apiConfig, &clientcmd.ConfigOverrides{}).ClientConfig()
		if err != nil {
			klog.Fatal(err)
		}
	} else {
		restConfig, err = rest.InClusterConfig()
		if err != nil {
			klog.Fatalf("failed to get kubeclient config for cluster: %v", err)
		}
	}

	kubeClient := kubeclient.NewForConfigOrDie(restConfig)
	dynamicClient := dynamic.NewForConfigOrDie(restConfig)

	provider, err := BuildReclusterProvider(&reclusterOptions{
		kubeClient:      kubeClient,
		dynamicClient:   dynamicClient,
		autoscalingOpts: &opts,
		discoveryOpts:   &do,
		resourceLimiter: rl,
		allNodesLister:  informerFactory.Core().V1().Nodes().Lister(),
	})

	if err != nil {
		klog.Fatal(err)
	}

	return provider
}

type reclusterOptions struct {
	kubeClient      kubeclient.Interface
	dynamicClient   dynamic.Interface
	autoscalingOpts *config.AutoscalingOptions
	discoveryOpts   *cloudprovider.NodeGroupDiscoveryOptions
	resourceLimiter *cloudprovider.ResourceLimiter
	allNodesLister  listersv1.NodeLister
}

// BuildReclusterProvider builds the recluster provider from options.
func BuildReclusterProvider(opts *reclusterOptions) (*ReclusterCloudProvider, error) {
	rcNodeManager := NewRcNodeManager(opts.dynamicClient)

	// List all RcNodes to create initial node groups
	rcNodes, err := rcNodeManager.ListRcNodes()
	if err != nil {
		return nil, fmt.Errorf("failed to list RcNodes: %v", err)
	}

	nodeGroups := make([]*ReclusterNodeGroup, 0, len(rcNodes))
	for _, rcNode := range rcNodes {
		ng := NewReclusterNodeGroup(rcNode, rcNodeManager, opts.autoscalingOpts)
		nodeGroups = append(nodeGroups, ng)
		klog.V(3).Infof("Created node group for RcNode '%s'", rcNode.Name)
	}

	klog.V(2).Infof("Recluster provider initialized with %d node groups", len(nodeGroups))

	return &ReclusterCloudProvider{
		nodeGroups:      nodeGroups,
		kubeClient:      opts.kubeClient,
		dynamicClient:   opts.dynamicClient,
		resourceLimiter: opts.resourceLimiter,
		allNodesLister:  opts.allNodesLister,
		rcNodeManager:   rcNodeManager,
		autoscalingOpts: opts.autoscalingOpts,
	}, nil
}

// getRcNodeNameFromProviderID extracts the RcNode name from a provider ID.
// Provider ID format: recluster://<rcnode-name>
func getRcNodeNameFromProviderID(providerID string) string {
	prefix := ProviderName + "://"
	if strings.HasPrefix(providerID, prefix) {
		return strings.TrimPrefix(providerID, prefix)
	}
	return providerID
}

// getProviderID creates a provider ID from an RcNode name.
func getProviderID(rcNodeName string) string {
	return fmt.Sprintf("%s://%s", ProviderName, rcNodeName)
}

// Ensure ReclusterCloudProvider implements CloudProvider interface
var _ cloudprovider.CloudProvider = (*ReclusterCloudProvider)(nil)

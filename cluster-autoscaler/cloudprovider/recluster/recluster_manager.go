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
	"context"
	"encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/klog/v2"
)

// RcNodeManager handles interactions with RcNode custom resources.
type RcNodeManager struct {
	dynamicClient dynamic.Interface
}

// NewRcNodeManager creates a new RcNodeManager.
func NewRcNodeManager(dynamicClient dynamic.Interface) *RcNodeManager {
	return &RcNodeManager{
		dynamicClient: dynamicClient,
	}
}

// ListRcNodes lists all RcNode custom resources in the cluster.
func (m *RcNodeManager) ListRcNodes() ([]*RcNode, error) {
	ctx := context.Background()

	unstructuredList, err := m.dynamicClient.Resource(RcNodeGVR).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list RcNodes: %v", err)
	}

	rcNodes := make([]*RcNode, 0, len(unstructuredList.Items))
	for _, item := range unstructuredList.Items {
		rcNode, err := unstructuredToRcNode(&item)
		if err != nil {
			klog.Warningf("Failed to convert unstructured to RcNode: %v", err)
			continue
		}
		rcNodes = append(rcNodes, rcNode)
	}

	return rcNodes, nil
}

// GetRcNode gets a specific RcNode by name.
func (m *RcNodeManager) GetRcNode(name string) (*RcNode, error) {
	ctx := context.Background()

	unstructuredObj, err := m.dynamicClient.Resource(RcNodeGVR).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get RcNode '%s': %v", name, err)
	}

	return unstructuredToRcNode(unstructuredObj)
}

// SetDesiredPhase sets the desired phase of an RcNode.
// This triggers the recluster controller to boot or shut down the physical node.
func (m *RcNodeManager) SetDesiredPhase(name string, phase NodePhase) error {
	ctx := context.Background()

	patch := map[string]interface{}{
		"spec": map[string]interface{}{
			"desiredPhase": string(phase),
		},
	}

	patchBytes, err := json.Marshal(patch)
	if err != nil {
		return fmt.Errorf("failed to marshal patch: %v", err)
	}

	_, err = m.dynamicClient.Resource(RcNodeGVR).Patch(
		ctx,
		name,
		types.MergePatchType,
		patchBytes,
		metav1.PatchOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to patch RcNode '%s': %v", name, err)
	}

	klog.V(3).Infof("Set RcNode '%s' desiredPhase to '%s'", name, phase)
	return nil
}

// unstructuredToRcNode converts an unstructured object to an RcNode.
func unstructuredToRcNode(obj *unstructured.Unstructured) (*RcNode, error) {
	rcNode := &RcNode{
		Name: obj.GetName(),
	}

	// Parse spec
	spec, found, err := unstructured.NestedMap(obj.Object, "spec")
	if err != nil {
		return nil, fmt.Errorf("failed to get spec: %v", err)
	}
	if found {
		if err := parseRcNodeSpec(spec, &rcNode.Spec); err != nil {
			return nil, fmt.Errorf("failed to parse spec: %v", err)
		}
	}

	// Parse status
	status, found, err := unstructured.NestedMap(obj.Object, "status")
	if err != nil {
		return nil, fmt.Errorf("failed to get status: %v", err)
	}
	if found {
		if err := parseRcNodeStatus(status, &rcNode.Status); err != nil {
			return nil, fmt.Errorf("failed to parse status: %v", err)
		}
	}

	return rcNode, nil
}

// parseRcNodeSpec parses the spec from a map.
func parseRcNodeSpec(data map[string]interface{}, spec *RcNodeSpec) error {
	// Parse nodeGroup
	if v, ok := data["nodeGroup"].(string); ok {
		spec.NodeGroup = v
	}

	// Parse desiredPhase
	if v, ok := data["desiredPhase"].(string); ok {
		spec.DesiredPhase = NodePhase(v)
	}

	// Parse labels
	if v, ok := data["labels"].(map[string]interface{}); ok {
		spec.Labels = make(map[string]string)
		for k, val := range v {
			if s, ok := val.(string); ok {
				spec.Labels[k] = s
			}
		}
	}

	// Parse resources
	if resources, ok := data["resources"].(map[string]interface{}); ok {
		if err := parseKubernetesResources(resources, &spec.Resources); err != nil {
			return err
		}
	}

	// Parse features
	if features, ok := data["features"].([]interface{}); ok {
		if err := parseFeatures(features, &spec.Features); err != nil {
			return err
		}
	}

	// Parse activation
	if activation, ok := data["activation"].(map[string]interface{}); ok {
		if err := parseActivationSpec(activation, &spec.Activation); err != nil {
			return err
		}
	}

	return nil
}

// parseKubernetesResources parses the kubernetes resources from a map.
func parseKubernetesResources(data map[string]interface{}, resources *KubernetesResources) error {
	if allocatable, ok := data["allocatable"].(map[string]interface{}); ok {
		resources.Allocatable = parseResourceMap(allocatable)
	}
	if reserved, ok := data["reserved"].(map[string]interface{}); ok {
		resources.Reserved = parseResourceMap(reserved)
	}
	return nil
}

// parseResourceMap parses a map of resource quantities
func parseResourceMap(data map[string]interface{}) map[string]resource.Quantity {
	result := make(map[string]resource.Quantity)
	for k, v := range data {
		if s, ok := v.(string); ok {
			if q, err := resource.ParseQuantity(s); err == nil {
				result[k] = q
			}
		}
	}
	return result
}

// parseFeatures parses the features array
func parseFeatures(data []interface{}, features *[]Feature) error {
	for _, item := range data {
		if featureMap, ok := item.(map[string]interface{}); ok {
			feature := Feature{}
			if v, ok := featureMap["name"].(string); ok {
				feature.Name = v
			}
			if v, ok := featureMap["type"].(string); ok {
				feature.Type = FeatureType(v)
			}
			if v, ok := featureMap["value"].(string); ok {
				feature.Value = v
			}
			if v, ok := featureMap["unit"].(string); ok {
				feature.Unit = v
			}
			if v, ok := featureMap["description"].(string); ok {
				feature.Description = v
			}
			*features = append(*features, feature)
		}
	}
	return nil
}

// parseActivationSpec parses the activation spec from a map.
func parseActivationSpec(data map[string]interface{}, activation *ActivationSpec) error {
	if v, ok := data["wakeMethod"].(string); ok {
		activation.WakeMethod = WakeMethod(v)
	}
	return nil
}

// parseRcNodeStatus parses the status from a map.
func parseRcNodeStatus(data map[string]interface{}, status *RcNodeStatus) error {
	if v, ok := data["currentPhase"].(string); ok {
		status.CurrentPhase = NodePhase(v)
	}
	if v, ok := data["message"].(string); ok {
		status.Message = v
	}
	return nil
}

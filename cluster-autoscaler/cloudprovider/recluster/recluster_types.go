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
	"k8s.io/apimachinery/pkg/api/resource"
)

// ProviderName is the name of the recluster cloud provider
const ProviderName = "recluster"

// WakeMethod defines how the node can be powered on
type WakeMethod string

const (
	// WakeMethodWOL uses Wake-on-LAN to power on the node
	WakeMethodWOL WakeMethod = "wol"
	// WakeMethodSmartPlug uses a smart plug to power on the node
	WakeMethodSmartPlug WakeMethod = "smartplug"
	// WakeMethodSSH uses SSH to wake/resume the node
	WakeMethodSSH WakeMethod = "ssh"
	// WakeMethodManual requires manual intervention to power on
	WakeMethodManual WakeMethod = "manual"
)

// NodePhase represents the desired operational state of the node
type NodePhase string

const (
	// NodePhaseOnline means the node should be running and available
	NodePhaseOnline NodePhase = "Online"
	// NodePhaseOffline means the node should be powered off
	NodePhaseOffline NodePhase = "Offline"
	// NodePhaseBooting means the node is booting up
	NodePhaseBooting NodePhase = "Booting"
	// NodePhaseShuttingDown means the node is shutting down
	NodePhaseShuttingDown NodePhase = "ShuttingDown"
	// NodePhaseError means the node is in an error state
	NodePhaseError NodePhase = "Error"
)

// FeatureType defines the type of a feature value
type FeatureType string

const (
	// FeatureTypeQuantity for Kubernetes resource quantities
	FeatureTypeQuantity FeatureType = "quantity"
	// FeatureTypeInteger for whole numbers
	FeatureTypeInteger FeatureType = "integer"
	// FeatureTypeFloat for decimal numbers
	FeatureTypeFloat FeatureType = "float"
	// FeatureTypeString for text values
	FeatureTypeString FeatureType = "string"
	// FeatureTypeBoolean for true/false values
	FeatureTypeBoolean FeatureType = "boolean"
)

// Feature represents a single characteristic of an RcNode
type Feature struct {
	// Name is the unique identifier for this feature
	Name string `json:"name"`
	// Type defines how to interpret the value
	Type FeatureType `json:"type,omitempty"`
	// Value is the string representation of the feature value
	Value string `json:"value"`
	// Unit is an optional display unit
	Unit string `json:"unit,omitempty"`
	// Description provides human-readable context
	Description string `json:"description,omitempty"`
}

// KubernetesResources defines the Kubernetes-native resources for scheduling
type KubernetesResources struct {
	// Allocatable resources available for pods
	Allocatable map[string]resource.Quantity `json:"allocatable,omitempty"`
	// Reserved resources for system daemons
	Reserved map[string]resource.Quantity `json:"reserved,omitempty"`
}

// ActivationSpec defines how to boot/shutdown the node
type ActivationSpec struct {
	// Method used to wake/power on the node
	WakeMethod WakeMethod `json:"wakeMethod"`
}

// RcNodeSpec defines the desired state of RcNode
type RcNodeSpec struct {
	// NodeGroup this node belongs to (for logical grouping)
	NodeGroup string `json:"nodeGroup,omitempty"`
	// DesiredPhase is the desired operational state of the node
	DesiredPhase NodePhase `json:"desiredPhase,omitempty"`
	// Activation defines how to boot/shutdown the node
	Activation ActivationSpec `json:"activation,omitempty"`
	// Resources defines the Kubernetes-native resources for scheduling
	Resources KubernetesResources `json:"resources,omitempty"`
	// Features is a flexible array of node characteristics
	Features []Feature `json:"features,omitempty"`
	// Labels are additional labels to apply to the node when it joins the cluster
	Labels map[string]string `json:"labels,omitempty"`
	// Taints to apply to the node when it joins the cluster
	Taints []string `json:"taints,omitempty"`
}

// RcNodeStatus defines the observed state of RcNode
type RcNodeStatus struct {
	// CurrentPhase is the current operational state of the node
	CurrentPhase NodePhase `json:"currentPhase,omitempty"`
	// Message provides additional information about the current state
	Message string `json:"message,omitempty"`
}

// RcNode represents an RcNode custom resource.
// This is a simplified representation used by the cloud provider.
type RcNode struct {
	// Name of the RcNode
	Name string
	// Spec is the desired state
	Spec RcNodeSpec
	// Status is the observed state
	Status RcNodeStatus
}

// GetFeature returns the feature with the given name, or nil if not found
func (r *RcNode) GetFeature(name string) *Feature {
	for i := range r.Spec.Features {
		if r.Spec.Features[i].Name == name {
			return &r.Spec.Features[i]
		}
	}
	return nil
}

// GetFeatureValue returns the value of the feature with the given name, or empty string if not found
func (r *RcNode) GetFeatureValue(name string) string {
	if f := r.GetFeature(name); f != nil {
		return f.Value
	}
	return ""
}

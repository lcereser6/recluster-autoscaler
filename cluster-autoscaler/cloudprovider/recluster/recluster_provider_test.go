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


import (
	"testing")


}	assert.Equal(t, 1, size)	size, _ = ng.TargetSize()	ng.UpdateFromRcNode(updatedRcNode)	updatedRcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)	// Update to online	assert.Equal(t, 0, size)	size, _ := ng.TargetSize()	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOffline, NodePhaseOffline)func TestUpdateFromRcNode(t *testing.T) {}	assert.Equal(t, cloudprovider.ErrNotImplemented, err)	assert.Error(t, err)	err := ng.Delete()	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupDelete(t *testing.T) {}	assert.Equal(t, cloudprovider.ErrNotImplemented, err)	assert.Error(t, err)	_, err := ng.Create()	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupCreate(t *testing.T) {}	assert.Contains(t, err.Error(), "does not belong")	assert.Error(t, err)	err := ng.DeleteNodes([]*apiv1.Node{node})	// Should fail because node doesn't belong to this group	}		},			ProviderID: "recluster://other-node",		Spec: apiv1.NodeSpec{		},			Name: "other-node",		ObjectMeta: metav1.ObjectMeta{	node := &apiv1.Node{	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupDeleteNodesDifferentGroup(t *testing.T) {}	assert.Contains(t, err.Error(), "min size reached")	assert.Error(t, err)	err := ng.DeleteNodes([]*apiv1.Node{node})	// Should fail because node is already at min size	}		},			ProviderID: "recluster://test-node",		Spec: apiv1.NodeSpec{		},			Name: "test-node",		ObjectMeta: metav1.ObjectMeta{	node := &apiv1.Node{	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOffline, NodePhaseOffline)func TestNodeGroupDeleteNodesError(t *testing.T) {}	assert.Contains(t, err.Error(), "must be negative")	assert.Error(t, err)	err = ng.DecreaseTargetSize(1)	assert.Contains(t, err.Error(), "must be negative")	assert.Error(t, err)	err := ng.DecreaseTargetSize(0)	// Should fail for non-negative delta	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOffline, NodePhaseOffline)func TestNodeGroupDecreaseSizeError(t *testing.T) {}	assert.Contains(t, err.Error(), "must be positive")	assert.Error(t, err)	err = ng2.IncreaseSize(0)	ng2 := NewReclusterNodeGroup(createTestRcNode("test-node-2", NodePhaseOffline, NodePhaseOffline), nil, nil)	// Should fail for non-positive delta	assert.Contains(t, err.Error(), "max size reached")	assert.Error(t, err)	err := ng.IncreaseSize(1)	// Should fail because node is already online (at max size)	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupIncreaseSizeError(t *testing.T) {}	assert.Contains(t, debug, "Online")	assert.Contains(t, debug, "max:1")	assert.Contains(t, debug, "min:0")	assert.Contains(t, debug, "test-node")	debug := ng.Debug()	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupDebug(t *testing.T) {}	assert.Equal(t, "16Gi", memory.String())	memory := node.Status.Allocatable[apiv1.ResourceMemory]	assert.Equal(t, "4", cpu.String())	cpu := node.Status.Allocatable[apiv1.ResourceCPU]	// Check allocatable resources	assert.Equal(t, "compute", node.Labels["node-type"])	assert.Equal(t, "linux", node.Labels["kubernetes.io/os"])	assert.Equal(t, "amd64", node.Labels["kubernetes.io/arch"])	// Check labels	assert.Equal(t, "recluster://test-node", node.Spec.ProviderID)	assert.Equal(t, "test-node", node.Name)	node := nodeInfo.Node()	assert.NotNil(t, nodeInfo)	assert.NoError(t, err)	nodeInfo, err := ng.TemplateNodeInfo()	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupTemplateNodeInfo(t *testing.T) {}	}		})			}				assert.Equal(t, tc.expectedState, instances[0].Status.State)				assert.Equal(t, "recluster://test-node", instances[0].Id)			if tc.expectedLen > 0 {			assert.Len(t, instances, tc.expectedLen)			assert.NoError(t, err)			instances, err := ng.Nodes()			ng := NewReclusterNodeGroup(rcNode, nil, nil)			rcNode := createTestRcNode("test-node", tc.currentPhase, tc.desiredPhase)		t.Run(tc.name, func(t *testing.T) {	for _, tc := range testCases {	}		},			expectedLen:  0,			desiredPhase: NodePhaseOffline,			currentPhase: NodePhaseOffline,			name:         "offline node returns no instances",		{		},			expectedState: cloudprovider.InstanceCreating,			expectedLen:   1,			desiredPhase:  NodePhaseOnline,			currentPhase:  NodePhaseOffline,			name:          "booting node returns creating instance",		{		},			expectedState: cloudprovider.InstanceRunning,			expectedLen:   1,			desiredPhase:  NodePhaseOnline,			currentPhase:  NodePhaseOnline,			name:          "online node returns running instance",		{	}{		expectedState cloudprovider.InstanceState		expectedLen   int		desiredPhase  NodePhase		currentPhase  NodePhase		name          string	testCases := []struct {func TestNodeGroupNodes(t *testing.T) {}	assert.False(t, ng.Autoprovisioned())	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupAutoprovisioned(t *testing.T) {}	assert.True(t, ng.Exist())	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupExist(t *testing.T) {}	assert.Equal(t, "my-test-node", ng.Id())	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("my-test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupId(t *testing.T) {}	}		})			assert.Equal(t, tc.expectedSize, size)			assert.NoError(t, err)			size, err := ng.TargetSize()			ng := NewReclusterNodeGroup(rcNode, nil, nil)			rcNode := createTestRcNode("test-node", tc.phase, tc.phase)		t.Run(tc.name, func(t *testing.T) {	for _, tc := range testCases {	}		},			expectedSize: 0,			phase:        NodePhaseStandby,			name:         "standby node has size 0",		{		},			expectedSize: 0,			phase:        NodePhaseOffline,			name:         "offline node has size 0",		{		},			expectedSize: 1,			phase:        NodePhaseOnline,			name:         "online node has size 1",		{	}{		expectedSize int		phase        NodePhase		name         string	testCases := []struct {func TestNodeGroupTargetSize(t *testing.T) {}	assert.Equal(t, 0, ng.MinSize())	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupMinSize(t *testing.T) {}	assert.Equal(t, 1, ng.MaxSize())	ng := NewReclusterNodeGroup(rcNode, nil, nil)	rcNode := createTestRcNode("test-node", NodePhaseOnline, NodePhaseOnline)func TestNodeGroupMaxSize(t *testing.T) {}	}		},			CurrentPhase: phase,		Status: RcNodeStatus{		},			},				"node-type": "compute",			Labels: map[string]string{			},				WakeMethod: WakeMethodWOL,			Activation: ActivationSpec{			},				Type:  "SSD",				Total: resource.MustParse("500Gi"),			Storage: StorageSpec{			},				Type:  "DDR4",				Total: resource.MustParse("16Gi"),			Memory: MemorySpec{			},				Threads:      16,				Cores:        8,				Model:        "Core-i7",				Vendor:       "Intel",				Architecture: "amd64",			Compute: ComputeSpec{			},				},					Memory: resource.MustParse("1Gi"),					CPU:    resource.MustParse("500m"),				SystemReserved: ResourceList{				},					Pods:   resource.MustParse("110"),					Memory: resource.MustParse("16Gi"),					CPU:    resource.MustParse("4"),				Allocatable: ResourceList{			Resources: NodeResources{			DesiredPhase: desiredPhase,		Spec: RcNodeSpec{		Name: name,	return &RcNode{func createTestRcNode(name string, phase NodePhase, desiredPhase NodePhase) *RcNode {}	}		})			assert.Equal(t, tc.expected, result)			result := getRcNodeNameFromProviderID(tc.providerID)		t.Run(tc.name, func(t *testing.T) {	for _, tc := range testCases {	}		},			expected:   "worker-1",			providerID: "worker-1",			name:       "just the name",		{		},			expected:   "my-worker-node-01",			providerID: "recluster://my-worker-node-01",			name:       "provider ID with dashes",		{		},			expected:   "worker-1",			providerID: "recluster://worker-1",			name:       "valid provider ID",		{	}{		expected   string		providerID string		name       string	testCases := []struct {func TestGetRcNodeNameFromProviderID(t *testing.T) {}	}		})			assert.Equal(t, tc.expected, result)			result := getProviderID(tc.rcNode)		t.Run(tc.name, func(t *testing.T) {	for _, tc := range testCases {	}		},			expected: "recluster://my-worker-node-01",			rcNode:   "my-worker-node-01",			name:     "name with dashes",		{		},			expected: "recluster://worker-1",			rcNode:   "worker-1",			name:     "simple name",		{	}{
	"github.com/stretchr/testify/assert"
	apiv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/autoscaler/cluster-autoscaler/cloudprovider"
)

func TestProviderName(t *testing.T) {
	assert.Equal(t, "recluster", ProviderName)
}

func TestGetProviderID(t *testing.T) {
	testCases := []struct {
		name     string
		rcNode   string
		expected string
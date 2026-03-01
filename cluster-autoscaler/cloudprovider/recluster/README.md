# Recluster Cloud Provider for Cluster Autoscaler

## Overview

The recluster cloud provider enables the Kubernetes Cluster Autoscaler to manage physical nodes represented as `RcNode` custom resources. Unlike traditional cloud providers where nodes are virtual machines in a cloud, recluster manages physical machines that can be powered on/off using various wake methods (Wake-on-LAN, smart plugs, or SSH).

## Key Concepts

### RcNodes as NodeGroups

In the recluster model:
- Each `RcNode` custom resource represents a unique physical machine
- Each `RcNode` maps to a single NodeGroup with `MaxSize=1` and `MinSize=0`
- Scaling up means booting a physical machine (setting `desiredPhase: Online`)
- Scaling down means shutting down a physical machine (setting `desiredPhase: Offline`)

### Node Phases

RcNodes have the following phases:
- `Online`: Node is running and available for workloads
- `Offline`: Node is powered off
- `Standby`: Node is in a low-power standby state

## Prerequisites

1. A Kubernetes cluster with the recluster controller installed
2. `RcNode` CRDs deployed in the cluster
3. RcNode resources created for each physical node you want to manage

## Configuration

### Deploying the Autoscaler

To use the recluster cloud provider, set the `--cloud-provider` flag to `recluster`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cluster-autoscaler
  namespace: kube-system
spec:
  template:
    spec:
      containers:
      - name: cluster-autoscaler
        image: your-registry/cluster-autoscaler:latest
        command:
        - ./cluster-autoscaler
        - --cloud-provider=recluster
        - --v=4
```

### RBAC Requirements

The cluster autoscaler needs permissions to read and update RcNode resources:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: cluster-autoscaler-recluster
rules:
- apiGroups: ["recluster.io"]
  resources: ["rcnodes"]
  verbs: ["get", "list", "watch", "update", "patch"]
- apiGroups: [""]
  resources: ["nodes"]
  verbs: ["get", "list", "watch", "delete"]
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
```

### Environment Variables

- `RECLUSTER_PROVIDER_MODE`: Set to `local` for development/testing outside the cluster

## Example RcNode Resource

```yaml
apiVersion: recluster.io/v1
kind: RcNode
metadata:
  name: worker-node-1
spec:
  nodeGroup: general-workers
  desiredPhase: Offline
  resources:
    allocatable:
      cpu: "4"
      memory: "16Gi"
      pods: "110"
    systemReserved:
      cpu: "500m"
      memory: "1Gi"
  compute:
    architecture: amd64
    vendor: Intel
    model: "Core i7-10700"
    cores: 8
    threads: 16
  memory:
    total: "16Gi"
    type: DDR4
  storage:
    total: "500Gi"
    type: SSD
  activation:
    wakeMethod: wol
    wolConfig:
      macAddress: "AA:BB:CC:DD:EE:FF"
      broadcastAddress: "192.168.1.255"
  labels:
    node-type: compute
    location: rack-1
```

## How It Works

### Scale Up

When the autoscaler determines that more resources are needed:

1. It identifies RcNodes that are currently `Offline`
2. It selects an appropriate RcNode based on resource requirements
3. It sets the RcNode's `spec.desiredPhase` to `Online`
4. The recluster controller receives the update and boots the physical machine
5. The node joins the cluster and becomes available for scheduling

### Scale Down

When the autoscaler determines that resources can be reclaimed:

1. It identifies nodes that are underutilized
2. It cordons and drains the node
3. It sets the corresponding RcNode's `spec.desiredPhase` to `Offline`
4. The recluster controller shuts down the physical machine
5. The node is removed from the cluster

## Provider ID Format

Nodes managed by the recluster provider have the following provider ID format:

```
recluster://<rcnode-name>
```

For example: `recluster://worker-node-1`

## Building

To build the cluster autoscaler with only the recluster provider:

```bash
make build-in-docker BUILD_TAGS="recluster"
```

To build with all providers including recluster:

```bash
make build-in-docker
```

## Development

### Running Locally

For local development:

```bash
export RECLUSTER_PROVIDER_MODE=local
export KUBECONFIG=~/.kube/config
./cluster-autoscaler --cloud-provider=recluster --v=4
```

### Testing

Run the recluster provider tests:

```bash
go test ./cloudprovider/recluster/...
```

## Limitations

1. **Max Size 1**: Each node group has a maximum size of 1 since each RcNode represents a unique physical machine
2. **Boot Time**: Physical machines take longer to boot than cloud VMs. Configure appropriate timeouts
3. **No Autoprovisioning**: New node groups cannot be created automatically; RcNode resources must be pre-created

## Troubleshooting

### Node not scaling up

1. Check that the RcNode exists: `kubectl get rcnodes`
2. Verify the RcNode's `desiredPhase` was updated: `kubectl get rcnode <name> -o yaml`
3. Check the recluster controller logs for wake errors

### Node not scaling down

1. Check if the node is protected by PodDisruptionBudgets
2. Verify there are no system pods preventing scale down
3. Check autoscaler logs for scale-down decisions

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for guidelines on contributing to this project.

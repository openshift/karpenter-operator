# Upstream EC2NodeClass fields not exposed on OpenshiftEC2NodeClass

`OpenshiftEC2NodeClass` wraps the upstream Karpenter AWS provider's `EC2NodeClass`, and the karpenter-operator translates one into the other (`pkg/controllers/nodeclass/ec2/spec.go`).
This file lists the upstream fields the wrapper does not expose on purpose, so later comparisons only need to look at fields added since.
Last compared against upstream `v1.15.4`.

## Not exposed yet

| Upstream field | Status |
|---|---|
| `spec.placementGroupSelector` | https://redhat.atlassian.net/browse/AUTOSCALE-1121 |
| `spec.connectionTracking` | https://redhat.atlassian.net/browse/AUTOSCALE-1122 |
| `spec.networkInterfaces` | https://redhat.atlassian.net/browse/AUTOSCALE-1123 |

## Not exposed on purpose

| Upstream field | Reason |
|---|---|
| `spec.amiSelectorTerms`, `spec.amiFamily` | The platform sets the RHCOS AMI from the NodeClass's release image. `amiFamily` is always `Custom`. |
| `spec.userData` | The platform generates the ignition user data for the NodeClass's release. |
| `spec.role`, `spec.instanceProfile` | The platform sets the instance profile from the HostedControlPlane. |
| `spec.context` | Reserved EC2 field. |
| `spec.ipPrefixCount` | Pre-assigns ENI prefixes for the AWS VPC CNI's prefix delegation. OVN-Kubernetes gives pods overlay addresses and never uses them, and the field does not change Karpenter's pod density calculation. |
| `spec.enclaveOptions` | Only enables Nitro Enclaves in the launch template and filters instance types. Using enclaves also needs the Nitro Enclaves allocator service, CLI and device plugin, which neither RHCOS nor OpenShift ships or supports. |
| `spec.kubelet.clusterDNS` | OpenShift configures the cluster DNS address on nodes. |
| `spec.kubelet` CEL expressions in `maxPods`, `kubeReserved`, `systemReserved` | Karpenter evaluates them per instance type, but with the `Custom` AMI family it does not render kubelet settings into user data. Kubelet settings reach OpenShift nodes as one static configuration per NodeClass, so nodes would not match what Karpenter scheduled for. |

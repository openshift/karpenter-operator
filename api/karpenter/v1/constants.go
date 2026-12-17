package v1

const (
	// KarpenterImageOverrideAnnotation overrides the Karpenter operand image that
	// the operator deploys in Management Cluster mode.
	KarpenterImageOverrideAnnotation = "autoscaling.openshift.io/karpenter-image"

	// KarpenterCoreE2EOverrideAnnotation is an annotation to be applied to a HostedCluster that allows
	// overriding the default behavior of the Karpenter Operator for upstream Karpenter core E2E testing purposes.
	KarpenterCoreE2EOverrideAnnotation = "hypershift.openshift.io/karpenter-core-e2e-override"

	// TokenSecretNodePoolAnnotation is used to annotate the Karpenter token secret with its hyperv1beta1.NodePool namespaced name.
	TokenSecretNodePoolAnnotation = "hypershift.openshift.io/nodePool"

	// UserDataAMILabel is a label set in the userData secret generated for karpenter instances.
	UserDataAMILabel = "hypershift.openshift.io/ami"

	// ManagedByKarpenterLabel is a label set on the token and userData secrets generated for karpenter instances.
	ManagedByKarpenterLabel = "hypershift.openshift.io/managed-by-karpenter"

	// ConditionTypeReady is the top-level readiness condition for the OpenshiftEC2NodeClass.
	// It is computed atomically by the EC2 node class controller, combining the upstream
	// EC2NodeClass readiness with the VersionResolved condition status.
	ConditionTypeReady = "Ready"

	// ConditionTypeVersionResolved indicates whether the spec.version was successfully resolved to a release image.
	ConditionTypeVersionResolved = "VersionResolved"

	// ConditionTypeSupportedVersionSkew signals whether the NodeClass spec.version falls within the
	// supported skew policy relative to the HostedControlPlane version.
	// NodeClass version cannot be higher than the HostedControlPlane version.
	// For 4.y versions, all versions support up to 3 minor version differences (n-3).
	// When false, the NodeClass will continue operating but there are no compatibility guarantees.
	ConditionTypeSupportedVersionSkew = "SupportedVersionSkew"

	// ConditionReasonVersionNotSpecified indicates that no spec.version was set,
	// so the NodeClass uses the control plane release image.
	ConditionReasonVersionNotSpecified = "VersionNotSpecified"

	// ConditionReasonVersionResolved indicates that spec.version was successfully
	// resolved to a release image via Cincinnati.
	ConditionReasonVersionResolved = "VersionResolved"

	// ConditionReasonResolutionFailed indicates that spec.version could not be
	// resolved to a release image.
	ConditionReasonResolutionFailed = "ResolutionFailed"

	// ConditionReasonUnsupportedSkew indicates that the NodeClass spec.version
	// falls outside the supported version skew policy relative to the control plane.
	ConditionReasonUnsupportedSkew = "UnsupportedSkew"

	// ConditionReasonAsExpected indicates that the version skew is within the
	// supported policy.
	ConditionReasonAsExpected = "AsExpected"
)

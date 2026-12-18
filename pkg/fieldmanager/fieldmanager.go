package fieldmanager

// KarpenterOperator is the operator's server-side apply manager. The API server
// persists this name in managedFields, so changing it does not transfer ownership.
// Controllers that apply independently to the same object and subresource must
// use distinct manager names.
const KarpenterOperator = "karpenter-operator"

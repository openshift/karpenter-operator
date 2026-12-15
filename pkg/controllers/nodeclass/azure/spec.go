package azurenodeclass

import (
	"fmt"

	openshiftkarpenterv1alpha1 "github.com/openshift/karpenter-operator/api/karpenter/v1alpha1"
	"github.com/openshift/karpenter-operator/pkg/hypershift"

	hyperv1beta1 "github.com/openshift/hypershift/api/hypershift/v1beta1"

	corev1 "k8s.io/api/core/v1"

	azurekarpenterv1beta1 "github.com/Azure/karpenter-provider-azure/pkg/apis/v1beta1"
	"github.com/samber/lo"
)

// defaultOSDiskSizeGiB matches the OS disk size of HyperShift NodePools created with the HCP CLI.
const defaultOSDiskSizeGiB int32 = 120

const (
	marketplacePublisherAnnotation = "hypershift.openshift.io/azure-marketplace-publisher"
	marketplaceOfferAnnotation     = "hypershift.openshift.io/azure-marketplace-offer"
	marketplaceSKUAnnotation       = "hypershift.openshift.io/azure-marketplace-sku"
	marketplaceVersionAnnotation   = "hypershift.openshift.io/azure-marketplace-version"
)

// SetDefaults fills in the values applied when an OpenShiftAzureNodeClass leaves them unset.
func SetDefaults(nodeClass *openshiftkarpenterv1alpha1.OpenShiftAzureNodeClass) {
	if nodeClass.Spec.OSDiskSizeGiB == 0 {
		nodeClass.Spec.OSDiskSizeGiB = defaultOSDiskSizeGiB
	}
}

// aksNodeClassSpec returns the AKSNodeClass spec for an OpenShiftAzureNodeClass.
// The Marketplace image and user data are left unset; they come from the ignition pipeline.
func aksNodeClassSpec(nodeClass *openshiftkarpenterv1alpha1.OpenShiftAzureNodeClass) azurekarpenterv1beta1.AKSNodeClassSpec {
	nodeClass = nodeClass.DeepCopy()
	SetDefaults(nodeClass)
	spec := nodeClass.Spec

	// Azure rejects securityProfile.encryptionAtHost on subscriptions without the EncryptionAtHost feature
	// registered, even when it is false, so the field is set only when host encryption is enabled and left
	// nil otherwise, matching the documented default of "Disabled".
	var security *azurekarpenterv1beta1.Security
	if spec.Security.Encryption.HostEncryption == openshiftkarpenterv1alpha1.AzureHostEncryptionEnabled {
		security = &azurekarpenterv1beta1.Security{EncryptionAtHost: new(true)}
	}

	return azurekarpenterv1beta1.AKSNodeClassSpec{
		VNETSubnetID: lo.EmptyableToPtr(spec.VNETSubnetID),
		// The image family doesn't select the image in OpenShift mode. It's set to the CRD default because it's part
		// of the drift hash: if it were unset, every update would store the current CRD default, and a changed
		// default would drift all nodes.
		ImageFamily:  new(azurekarpenterv1beta1.UbuntuImageFamily),
		OSDiskSizeGB: new(spec.OSDiskSizeGiB),
		Tags:         spec.Tags,
		MaxPods:      lo.EmptyableToPtr(spec.Kubelet.MaxPods),
		Security:     security,
	}
}

// reconcileAKSNodeClassRelease adds the images and user data from the user data Secret to the desired spec.
// Unpinned NodeClasses keep their current values while the control plane upgrades.
func reconcileAKSNodeClassRelease(desired *azurekarpenterv1beta1.AKSNodeClassSpec, current azurekarpenterv1beta1.AKSNodeClassSpec, nodeClass *openshiftkarpenterv1alpha1.OpenShiftAzureNodeClass, hcp *hyperv1beta1.HostedControlPlane, userDataSecret *corev1.Secret) error {
	// Unpinned NodeClasses keep their current userData and images while the control plane upgrades.
	// This also holds back rotated ignition tokens, which is fine: a token is valid for 11h and rotated
	// after half of that, so a replaced token stays valid for another 5.5h.
	if hypershift.WaitsForControlPlaneUpgrade(hcp, nodeClass.Spec.Version) && current.UserData != nil && len(current.MarketplaceImages) > 0 {
		desired.UserData = current.UserData
		desired.MarketplaceImages = current.MarketplaceImages
		return nil
	}

	marketplaceImages, err := marketplaceImagesFromUserDataSecret(userDataSecret)
	if err != nil {
		return err
	}
	desired.UserData = new(string(userDataSecret.Data["value"]))
	desired.MarketplaceImages = marketplaceImages
	return nil
}

// marketplaceImagesFromUserDataSecret returns the Azure Marketplace image URN from the annotations of the user data Secret.
// Only the unsuffixed amd64 keys are read; further image metadata changes are tracked in AUTOSCALE-1084.
func marketplaceImagesFromUserDataSecret(secret *corev1.Secret) ([]string, error) {
	for _, annotation := range []string{
		marketplacePublisherAnnotation,
		marketplaceOfferAnnotation,
		marketplaceSKUAnnotation,
		marketplaceVersionAnnotation,
	} {
		if secret.Annotations[annotation] == "" {
			return nil, fmt.Errorf("user data secret %s/%s has missing or empty annotation %q", secret.Namespace, secret.Name, annotation)
		}
	}

	// TODO(LucasAndFlores): This formatting should be removed after we merge AUTOSCALE-1084 in hypershift.
	return []string{fmt.Sprintf("%s:%s:%s:%s",
		secret.Annotations[marketplacePublisherAnnotation],
		secret.Annotations[marketplaceOfferAnnotation],
		secret.Annotations[marketplaceSKUAnnotation],
		secret.Annotations[marketplaceVersionAnnotation],
	)}, nil
}

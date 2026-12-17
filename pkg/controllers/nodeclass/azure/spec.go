package azurenodeclass

import (
	"cmp"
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
	marketplaceImageAMD64URNAnnotation = "azure-marketplace-image-urn.karpenter.hypershift.openshift.io/amd64"
	marketplaceImageARM64URNAnnotation = "azure-marketplace-image-urn.karpenter.hypershift.openshift.io/arm64"
)

// aksNodeClassSpec returns the AKSNodeClass spec for an OpenShiftAzureNodeClass.
// The Marketplace image and user data are left unset; they come from the ignition pipeline.
func aksNodeClassSpec(spec openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec) azurekarpenterv1beta1.AKSNodeClassSpec {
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
		OSDiskSizeGB: new(cmp.Or(spec.OSDiskSizeGiB, defaultOSDiskSizeGiB)),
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

// marketplaceImagesFromUserDataSecret returns the Azure Marketplace image URNs from the user data Secret.
func marketplaceImagesFromUserDataSecret(secret *corev1.Secret) ([]string, error) {
	marketplaceImages := []string{}
	for _, annotation := range []string{marketplaceImageAMD64URNAnnotation, marketplaceImageARM64URNAnnotation} {
		if urn := secret.Annotations[annotation]; urn != "" {
			marketplaceImages = append(marketplaceImages, urn)
		}
	}
	if len(marketplaceImages) == 0 {
		return nil, fmt.Errorf("user data secret %s/%s has no Azure Marketplace image URN annotations", secret.Namespace, secret.Name)
	}

	return marketplaceImages, nil
}

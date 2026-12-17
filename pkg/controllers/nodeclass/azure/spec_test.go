package azurenodeclass

import (
	"testing"

	. "github.com/onsi/gomega"

	openshiftkarpenterv1 "github.com/openshift/karpenter-operator/api/karpenter/v1"
	openshiftkarpenterv1alpha1 "github.com/openshift/karpenter-operator/api/karpenter/v1alpha1"

	hyperv1beta1 "github.com/openshift/hypershift/api/hypershift/v1beta1"

	azurekarpenterv1beta1 "github.com/Azure/karpenter-provider-azure/pkg/apis/v1beta1"
)

func TestAKSNodeClassSpec(t *testing.T) {
	tests := map[string]struct {
		spec openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec
		want azurekarpenterv1beta1.AKSNodeClassSpec
	}{
		"When the spec is empty, it should set the platform defaults for the image family and OS disk size": {
			spec: openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec{},
			want: azurekarpenterv1beta1.AKSNodeClassSpec{
				ImageFamily:  new("Ubuntu"),
				OSDiskSizeGB: new(int32(120)),
			},
		},
		"When all fields are set, it should map each of them to the AKSNodeClass": {
			spec: openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec{
				VNETSubnetID:  "/subscriptions/0a8b5c3e-6f1d-4b2a-9c7e-2d4f8a1b3c5e/resourceGroups/example-rg/providers/Microsoft.Network/virtualNetworks/example-vnet/subnets/example-subnet",
				OSDiskSizeGiB: 256,
				Tags:          map[string]string{"cost-center": "platform"},
				Kubelet:       openshiftkarpenterv1.KubeletConfiguration{MaxPods: 110},
				Security: openshiftkarpenterv1alpha1.AzureSecurity{
					Encryption: openshiftkarpenterv1alpha1.AzureEncryption{
						HostEncryption: openshiftkarpenterv1alpha1.AzureHostEncryptionEnabled,
					},
				},
				Version: "4.21.3",
			},
			want: azurekarpenterv1beta1.AKSNodeClassSpec{
				VNETSubnetID: new("/subscriptions/0a8b5c3e-6f1d-4b2a-9c7e-2d4f8a1b3c5e/resourceGroups/example-rg/providers/Microsoft.Network/virtualNetworks/example-vnet/subnets/example-subnet"),
				ImageFamily:  new("Ubuntu"),
				OSDiskSizeGB: new(int32(256)),
				Tags:         map[string]string{"cost-center": "platform"},
				MaxPods:      new(int32(110)),
				Security: &azurekarpenterv1beta1.Security{
					EncryptionAtHost: new(true),
				},
			},
		},
		"When encryption at host is disabled, it should leave the AKSNodeClass security unset": {
			spec: openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec{
				Security: openshiftkarpenterv1alpha1.AzureSecurity{
					Encryption: openshiftkarpenterv1alpha1.AzureEncryption{
						HostEncryption: openshiftkarpenterv1alpha1.AzureHostEncryptionDisabled,
					},
				},
			},
			want: azurekarpenterv1beta1.AKSNodeClassSpec{
				ImageFamily:  new("Ubuntu"),
				OSDiskSizeGB: new(int32(120)),
			},
		},
		"When the kubelet is configured without maxPods, it should leave maxPods unset": {
			spec: openshiftkarpenterv1alpha1.OpenShiftAzureNodeClassSpec{
				Kubelet: openshiftkarpenterv1.KubeletConfiguration{PodsPerCore: 10},
			},
			want: azurekarpenterv1beta1.AKSNodeClassSpec{
				ImageFamily:  new("Ubuntu"),
				OSDiskSizeGB: new(int32(120)),
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			got := aksNodeClassSpec(tc.spec)
			g.Expect(got).To(Equal(tc.want))
		})
	}
}

func TestReconcileAKSNodeClassReleaseMarketplaceImages(t *testing.T) {
	tests := map[string]struct {
		marketplaceAnnotations map[string]string
		wantImages             []string
		wantError              string
	}{
		"When only the amd64 Marketplace image URN exists, it should use it": {
			marketplaceAnnotations: map[string]string{marketplaceImageAMD64URNAnnotation: marketplaceImageURN421},
			wantImages:             []string{marketplaceImageURN421},
		},
		"When only the arm64 Marketplace image URN exists, it should use it": {
			marketplaceAnnotations: map[string]string{marketplaceImageARM64URNAnnotation: marketplaceImageURN421ARM64},
			wantImages:             []string{marketplaceImageURN421ARM64},
		},
		"When amd64 and arm64 Marketplace image URNs exist, it should use both in architecture order": {
			marketplaceAnnotations: map[string]string{
				marketplaceImageAMD64URNAnnotation: marketplaceImageURN421,
				marketplaceImageARM64URNAnnotation: marketplaceImageURN421ARM64,
			},
			wantImages: []string{marketplaceImageURN421, marketplaceImageURN421ARM64},
		},
		"When Marketplace image URNs are missing, it should return an error": {
			wantError: "has no Azure Marketplace image URN annotations",
		},
		"When Marketplace image URNs are empty, it should return an error": {
			marketplaceAnnotations: map[string]string{
				marketplaceImageAMD64URNAnnotation: "",
				marketplaceImageARM64URNAnnotation: "",
			},
			wantError: "has no Azure Marketplace image URN annotations",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			secret := newUserDataSecret(userData421, tc.marketplaceAnnotations)

			desired := azurekarpenterv1beta1.AKSNodeClassSpec{}
			err := reconcileAKSNodeClassRelease(&desired, azurekarpenterv1beta1.AKSNodeClassSpec{}, newNodeClass(), stableHCP(), secret)
			if tc.wantError != "" {
				g.Expect(err).To(MatchError(ContainSubstring(tc.wantError)))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(desired.MarketplaceImages).To(Equal(tc.wantImages))
		})
	}
}

func TestReconcileAKSNodeClassReleaseUpgradePreservation(t *testing.T) {
	marketplaceImages421 := []string{"azureopenshift:aro4:aro_421:9.6.20251015"}
	tests := map[string]struct {
		current   azurekarpenterv1beta1.AKSNodeClassSpec
		hcp       *hyperv1beta1.HostedControlPlane
		version   string
		wantError bool
	}{
		"When an unpinned NodeClass is waiting for an upgrade, it should preserve its release without validating unused image annotations": {
			current:   newAKSNodeClass(userData421, marketplaceImages421).Spec,
			hcp:       upgradingHCP(),
			wantError: false,
		},
		"When the control plane upgrade has completed, it should reject missing image annotations": {
			current:   newAKSNodeClass(userData421, marketplaceImages421).Spec,
			hcp:       upgradedHCP(),
			wantError: true,
		},
		"When the AKSNodeClass is new during an upgrade, it should reject missing image annotations": {
			hcp:       upgradingHCP(),
			wantError: true,
		},
		"When the NodeClass has a pinned version during an upgrade, it should reject missing image annotations": {
			current:   newAKSNodeClass(userData421, marketplaceImages421).Spec,
			hcp:       upgradingHCP(),
			version:   "4.21.10",
			wantError: true,
		},
		"When the current user data is unset during an upgrade, it should reject missing image annotations": {
			current:   azurekarpenterv1beta1.AKSNodeClassSpec{MarketplaceImages: marketplaceImages421},
			hcp:       upgradingHCP(),
			wantError: true,
		},
		"When the current marketplace images are unset during an upgrade, it should reject missing image annotations": {
			current:   azurekarpenterv1beta1.AKSNodeClassSpec{UserData: new(userData421)},
			hcp:       upgradingHCP(),
			wantError: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			userDataSecret := newUserDataSecret(userData422, map[string]string{marketplaceImageAMD64URNAnnotation: marketplaceImageURN422})
			delete(userDataSecret.Annotations, marketplaceImageAMD64URNAnnotation)
			nodeClass := newNodeClass()
			nodeClass.Spec.Version = tc.version

			got := aksNodeClassSpec(nodeClass.Spec)
			err := reconcileAKSNodeClassRelease(&got, tc.current, nodeClass, tc.hcp, userDataSecret)
			if tc.wantError {
				g.Expect(err).To(MatchError(ContainSubstring("has no Azure Marketplace image URN annotations")))
				return
			}
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(got.UserData).To(Equal(new(userData421)))
			g.Expect(got.MarketplaceImages).To(Equal(marketplaceImages421))
			g.Expect(got.OSDiskSizeGB).To(Equal(new(int32(256))))
		})
	}
}

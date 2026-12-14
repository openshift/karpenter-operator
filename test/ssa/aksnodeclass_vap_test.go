//go:build envtest

package ssa

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/openshift/karpenter-operator/pkg/cloudprovider/azure"
	testfake "github.com/openshift/karpenter-operator/test/pkg/fake"

	admissionv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestAKSNodeClassVAPReconcile(t *testing.T) {
	t.Run("When the Azure policy and binding are reconciled, it should create them and keep their resource versions on repeat applies", func(t *testing.T) {
		g := NewWithT(t)
		ctx := t.Context()
		hostedClient, err := client.New(startAKSNodeClassEnvtest(t), client.Options{})
		g.Expect(err).NotTo(HaveOccurred())
		mgr := &testfake.Manager{Cl: hostedClient}
		hostedCluster := &testfake.Cluster{Cl: hostedClient}
		controllers := (&azure.Provider{}).HCPNodeClassProvider().NewControllers(mgr, hostedCluster, "clusters-example")
		vapController := controllers[1].(reconcile.Reconciler)

		policy := &admissionv1.ValidatingAdmissionPolicy{ObjectMeta: metav1.ObjectMeta{Name: "karpenter.aksnodeclass.hypershift.io"}}
		binding := &admissionv1.ValidatingAdmissionPolicyBinding{ObjectMeta: metav1.ObjectMeta{Name: "karpenter-binding.aksnodeclass.hypershift.io"}}

		// Create the policy and binding and check the defaults and SSA ownership.
		_, err = vapController.Reconcile(ctx, ctrl.Request{})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(hostedClient.Get(ctx, client.ObjectKeyFromObject(policy), policy)).To(Succeed())
		g.Expect(hostedClient.Get(ctx, client.ObjectKeyFromObject(binding), binding)).To(Succeed())
		g.Expect(policy.Spec.FailurePolicy).To(Equal(new(admissionv1.Fail)))
		g.Expect(policy.Spec.MatchConstraints.MatchPolicy).To(Equal(new(admissionv1.Equivalent)))
		g.Expect(operatorAppliedFields(policy)).To(ContainSubstring("exclude-hcco-user"))
		g.Expect(operatorAppliedFields(binding)).To(ContainSubstring("validationActions"))

		// Reconcile again and check that neither object is updated.
		policyRV, bindingRV := policy.ResourceVersion, binding.ResourceVersion
		_, err = vapController.Reconcile(ctx, ctrl.Request{})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(hostedClient.Get(ctx, client.ObjectKeyFromObject(policy), policy)).To(Succeed())
		g.Expect(hostedClient.Get(ctx, client.ObjectKeyFromObject(binding), binding)).To(Succeed())
		g.Expect(policy.ResourceVersion).To(Equal(policyRV))
		g.Expect(binding.ResourceVersion).To(Equal(bindingRV))
	})
}

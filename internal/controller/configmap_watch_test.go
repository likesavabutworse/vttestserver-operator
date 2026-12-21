package controller

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	vtv1 "github.com/likesavabutworse/vttestserver-operator/api/v1alpha1"
)

// The manager watches ConfigMaps as metadata only and reads their data from the API server.
// This runs it with the options of cmd/main.go and checks that ConfigMap changes still reach the servers.
var _ = Describe("ConfigMap inputs through the manager", func() {
	var (
		ns      string
		stop    context.CancelFunc
		stopped = make(chan struct{})
		fake    = &fakeVitess{}
	)

	BeforeEach(func() {
		ns = newNamespace()
		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:     scheme.Scheme,
			Client:     ClientOptions(),
			Cache:      CacheOptions(nil),
			Metrics:    metricsserver.Options{BindAddress: "0"},
			Controller: config.Controller{SkipNameValidation: new(true)},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect((&VTTestServerReconciler{
			Client: mgr.GetClient(), Scheme: mgr.GetScheme(), DatactlImage: "datactl:test", Dial: fake.dial,
		}).SetupWithManager(mgr)).To(Succeed())

		var mgrCtx context.Context
		mgrCtx, stop = context.WithCancel(ctx)
		go func() {
			defer GinkgoRecover()
			defer close(stopped)
			Expect(mgr.Start(mgrCtx)).To(Succeed())
		}()
		Expect(mgr.GetCache().WaitForCacheSync(mgrCtx)).To(BeTrue())
	})

	AfterEach(func() {
		stop()
		Eventually(stopped, 30*time.Second).Should(BeClosed())
	})

	It("applies a VSchema when its ConfigMap appears, and again when it changes", func() {
		s := baseServer(ns, "shop")
		s.Spec.VSchema = &vtv1.VSchemaSource{ConfigMapRef: corev1.LocalObjectReference{Name: "vs"}}
		Expect(k8sClient.Create(ctx, s)).To(Succeed())
		makePod(s, true, nil)

		readyReason := func() string {
			c := meta.FindStatusCondition(getServer(s).Status.Conditions, vtv1.ConditionReady)
			if c == nil {
				return ""
			}
			return c.Reason
		}
		Eventually(readyReason, 10*time.Second).Should(Equal("InputsMissing"))

		Expect(k8sClient.Create(ctx, configMap(ns, "vs", map[string]string{"commerce.json": commerceVSchema}))).To(Succeed())
		Eventually(readyReason, 10*time.Second).Should(Equal("Ready"))
		Expect(fake.calls()).To(Equal(1))

		var cm corev1.ConfigMap
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "vs"}, &cm)).To(Succeed())
		cm.Data["commerce.json"] = `{"tables": {"t": {}}}`
		Expect(k8sClient.Update(ctx, &cm)).To(Succeed())
		Eventually(fake.calls, 10*time.Second).Should(Equal(2))
	})
})

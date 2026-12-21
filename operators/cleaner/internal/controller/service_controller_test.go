package controller

import (
	"context"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k6iov1alpha1 "github.com/grafana/k6-operator/api/v1alpha1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// orphanScheme has the kinds the Service and ConfigMap reconcilers and the
// failed resources collector read.
func orphanScheme() *runtime.Scheme {
	s := runtime.NewScheme()
	Expect(corev1.AddToScheme(s)).To(Succeed())
	Expect(batchv1.AddToScheme(s)).To(Succeed())
	Expect(k6iov1alpha1.AddToScheme(s)).To(Succeed())
	return s
}

// testRun is the name of the TestRun the runner Services in these tests belong to.
const testRun = "tr"

func testRunInStage(stage string) *k6iov1alpha1.TestRun {
	return &k6iov1alpha1.TestRun{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testRun,
			Namespace: testNamespace,
			Labels:    map[string]string{labelGeneratedBy: generatedByTestudo},
		},
		Status: k6iov1alpha1.TestRunStatus{Stage: k6iov1alpha1.Stage(stage)},
	}
}

func runnerService(age time.Duration) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:              testRun + "-service-1",
			Namespace:         testNamespace,
			CreationTimestamp: metav1.NewTime(time.Now().Add(-age)),
			Labels:            map[string]string{labelApp: "k6", "runner": "true", "k6_cr": testRun},
		},
		Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{{Port: 6565}}},
	}
}

var _ = Describe("Service Controller", func() {
	var ctx context.Context

	reconcile := func(objs ...client.Object) (client.Client, ctrl.Result, error) {
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(objs...).Build()
		r := &ServiceReconciler{Client: c, Scheme: c.Scheme()}
		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNamespace, Name: "tr-service-1"}})
		return c, res, err
	}
	exists := func(c client.Client) bool {
		err := c.Get(ctx, types.NamespacedName{Namespace: testNamespace, Name: "tr-service-1"}, &corev1.Service{})
		if apierrors.IsNotFound(err) {
			return false
		}
		Expect(err).NotTo(HaveOccurred())
		return true
	}

	BeforeEach(func() { ctx = context.Background() })

	It("deletes the Service of a TestRun that is gone", func() {
		c, _, err := reconcile(runnerService(time.Hour))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeFalse())
	})

	DescribeTable("deletes the Service of a TestRun that has ended",
		func(stage string) {
			c, _, err := reconcile(runnerService(time.Hour), testRunInStage(stage))
			Expect(err).NotTo(HaveOccurred())
			Expect(exists(c)).To(BeFalse())
		},
		Entry("finished", "finished"),
		Entry("error", "error"),
	)

	It("keeps the Service of a TestRun that is running, and looks again later", func() {
		c, res, err := reconcile(runnerService(time.Hour), testRunInStage("started"))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeTrue())
		Expect(res.RequeueAfter).To(Equal(NotFinishedRequeueInterval))
	})

	It("keeps a Service younger than the deletion threshold", func() {
		c, res, err := reconcile(runnerService(time.Minute))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeTrue())
		Expect(res.RequeueAfter).To(BeNumerically(">", 0))
	})

	It("keeps a Service that names no TestRun", func() {
		svc := runnerService(time.Hour)
		svc.Labels = map[string]string{labelApp: "k6"}
		c, _, err := reconcile(svc)
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeTrue())
	})
})

var _ = Describe("ConfigMap Controller and TestRuns", func() {
	var ctx context.Context

	archive := func(age time.Duration) *corev1.ConfigMap {
		created := time.Now().Add(-age)
		return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{
			Name:              runAllTestRun,
			Namespace:         testNamespace,
			CreationTimestamp: metav1.NewTime(created),
			Labels: map[string]string{
				labelGeneratedBy:         generatedByTestudo,
				"uniq_name":              "tr",
				labelGenerationTimestamp: strconv.FormatInt(created.UnixMilli(), 10),
			},
		}}
	}
	reconcile := func(objs ...client.Object) (bool, ctrl.Result) {
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(objs...).Build()
		r := &ConfigMapReconciler{Client: c, Scheme: c.Scheme()}
		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNamespace, Name: runAllTestRun}})
		Expect(err).NotTo(HaveOccurred())
		err = c.Get(ctx, types.NamespacedName{Namespace: testNamespace, Name: runAllTestRun}, &corev1.ConfigMap{})
		if apierrors.IsNotFound(err) {
			return false, res
		}
		Expect(err).NotTo(HaveOccurred())
		return true, res
	}

	BeforeEach(func() { ctx = context.Background() })

	It("deletes the ConfigMap of a TestRun that is gone", func() {
		kept, _ := reconcile(archive(time.Hour))
		Expect(kept).To(BeFalse())
	})

	It("deletes the ConfigMap of a TestRun that has finished", func() {
		kept, _ := reconcile(archive(time.Hour), testRunInStage("finished"))
		Expect(kept).To(BeFalse())
	})

	It("keeps the ConfigMap of a TestRun that is running", func() {
		kept, res := reconcile(archive(time.Hour), testRunInStage("started"))
		Expect(kept).To(BeTrue())
		Expect(res.RequeueAfter).To(Equal(NotFinishedRequeueInterval))
	})

	It("keeps a new ConfigMap whose TestRun is not there yet", func() {
		kept, _ := reconcile(archive(time.Minute))
		Expect(kept).To(BeTrue())
	})
})

var _ = Describe("TestRun Controller and stuck TestRuns", func() {
	reconcile := func(stage string, age time.Duration) bool {
		ctx := context.Background()
		tr := testRunInStage(stage)
		tr.CreationTimestamp = metav1.NewTime(time.Now().Add(-age))
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(tr).Build()
		r := &TestRunReconciler{Client: c, Scheme: c.Scheme()}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNamespace, Name: "tr"}})
		Expect(err).NotTo(HaveOccurred())
		err = c.Get(ctx, types.NamespacedName{Namespace: testNamespace, Name: "tr"}, &k6iov1alpha1.TestRun{})
		if apierrors.IsNotFound(err) {
			return false
		}
		Expect(err).NotTo(HaveOccurred())
		return true
	}

	DescribeTable("deletes a TestRun that has not started after StuckTestRunThreshold",
		func(stage string) {
			Expect(reconcile(stage, StuckTestRunThreshold+time.Minute)).To(BeFalse())
		},
		Entry("no stage", ""),
		Entry("initialization", "initialization"),
		Entry("initialized", "initialized"),
		Entry("created", "created"),
	)

	It("keeps a TestRun that has not started, before StuckTestRunThreshold", func() {
		Expect(reconcile("initialization", StuckTestRunThreshold-time.Minute)).To(BeTrue())
	})

	It("keeps a TestRun that has started, before MaxTestRunAge", func() {
		Expect(reconcile("started", MaxTestRunAge-time.Minute)).To(BeTrue())
	})

	DescribeTable("deletes a TestRun that has not ended after MaxTestRunAge",
		func(stage string) {
			Expect(reconcile(stage, MaxTestRunAge+time.Minute)).To(BeFalse())
		},
		Entry("started", "started"),
		Entry("stopped", "stopped"),
	)
})

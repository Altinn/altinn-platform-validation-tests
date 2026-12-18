package controller

import (
	"context"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k6iov1alpha1 "github.com/grafana/k6-operator/api/v1alpha1"
	"github.com/prometheus/client_golang/prometheus/testutil"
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

func testRunInStage(name, stage string) *k6iov1alpha1.TestRun {
	return &k6iov1alpha1.TestRun{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default",
			Labels:    map[string]string{"generated-by": "testudo"},
		},
		Status: k6iov1alpha1.TestRunStatus{Stage: k6iov1alpha1.Stage(stage)},
	}
}

func runnerService(testRun string, age time.Duration) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:              testRun + "-service-1",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(time.Now().Add(-age)),
			Labels:            map[string]string{"app": "k6", "runner": "true", "k6_cr": testRun},
		},
		Spec: corev1.ServiceSpec{Ports: []corev1.ServicePort{{Port: 6565}}},
	}
}

var _ = Describe("Service Controller", func() {
	var ctx context.Context

	reconcile := func(objs ...client.Object) (client.Client, ctrl.Result, error) {
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(objs...).Build()
		r := &ServiceReconciler{Client: c, Scheme: c.Scheme()}
		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "tr-service-1"}})
		return c, res, err
	}
	exists := func(c client.Client) bool {
		err := c.Get(ctx, types.NamespacedName{Namespace: "default", Name: "tr-service-1"}, &corev1.Service{})
		if apierrors.IsNotFound(err) {
			return false
		}
		Expect(err).NotTo(HaveOccurred())
		return true
	}

	BeforeEach(func() { ctx = context.Background() })

	It("deletes the Service of a TestRun that is gone", func() {
		c, _, err := reconcile(runnerService("tr", time.Hour))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeFalse())
	})

	DescribeTable("deletes the Service of a TestRun that has ended",
		func(stage string) {
			c, _, err := reconcile(runnerService("tr", time.Hour), testRunInStage("tr", stage))
			Expect(err).NotTo(HaveOccurred())
			Expect(exists(c)).To(BeFalse())
		},
		Entry("finished", "finished"),
		Entry("error", "error"),
	)

	It("keeps the Service of a TestRun that is running, and looks again later", func() {
		c, res, err := reconcile(runnerService("tr", time.Hour), testRunInStage("tr", "started"))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeTrue())
		Expect(res.RequeueAfter).To(Equal(NotFinishedRequeueInterval))
	})

	It("keeps a Service younger than the deletion threshold", func() {
		c, res, err := reconcile(runnerService("tr", time.Minute))
		Expect(err).NotTo(HaveOccurred())
		Expect(exists(c)).To(BeTrue())
		Expect(res.RequeueAfter).To(BeNumerically(">", 0))
	})

	It("keeps a Service that names no TestRun", func() {
		svc := runnerService("tr", time.Hour)
		svc.Labels = map[string]string{"app": "k6"}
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
			Name:              "run-all-tr",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(created),
			Labels: map[string]string{
				"generated-by":         "testudo",
				"uniq_name":            "tr",
				"generation_timestamp": strconv.FormatInt(created.UnixMilli(), 10),
			},
		}}
	}
	reconcile := func(objs ...client.Object) (bool, ctrl.Result) {
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(objs...).Build()
		r := &ConfigMapReconciler{Client: c, Scheme: c.Scheme()}
		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "run-all-tr"}})
		Expect(err).NotTo(HaveOccurred())
		err = c.Get(ctx, types.NamespacedName{Namespace: "default", Name: "run-all-tr"}, &corev1.ConfigMap{})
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
		kept, _ := reconcile(archive(time.Hour), testRunInStage("tr", "finished"))
		Expect(kept).To(BeFalse())
	})

	It("keeps the ConfigMap of a TestRun that is running", func() {
		kept, res := reconcile(archive(time.Hour), testRunInStage("tr", "started"))
		Expect(kept).To(BeTrue())
		Expect(res.RequeueAfter).To(Equal(NotFinishedRequeueInterval))
	})

	It("keeps a new ConfigMap whose TestRun is not there yet", func() {
		kept, _ := reconcile(archive(time.Minute))
		Expect(kept).To(BeTrue())
	})
})

var _ = Describe("FailedResourcesCollector", func() {
	It("counts the failed TestRuns, Jobs and Pods of the k6 tests by namespace", func() {
		labels := map[string]string{"app": "k6"}
		objs := []client.Object{
			testRunInStage("failed", "error"),
			testRunInStage("ok", "finished"),
			&batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: "failed-job", Namespace: "other", Labels: labels},
				Status: batchv1.JobStatus{Conditions: []batchv1.JobCondition{
					{Type: batchv1.JobFailed, Status: corev1.ConditionTrue},
				}},
			},
			&corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: "failed-pod", Namespace: "default", Labels: labels},
				Status:     corev1.PodStatus{Phase: corev1.PodFailed},
			},
			&corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: "not-ours", Namespace: "default"},
				Status:     corev1.PodStatus{Phase: corev1.PodFailed},
			},
		}
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(objs...).Build()

		expected := `
# HELP cleaneroperator_failed_resources Number of TestRuns, Jobs and Pods of the k6 tests in a failed state, by namespace and kind.
# TYPE cleaneroperator_failed_resources gauge
cleaneroperator_failed_resources{k8s_namespace="default",kind="job"} 0
cleaneroperator_failed_resources{k8s_namespace="default",kind="pod"} 1
cleaneroperator_failed_resources{k8s_namespace="default",kind="testrun"} 1
cleaneroperator_failed_resources{k8s_namespace="other",kind="job"} 1
cleaneroperator_failed_resources{k8s_namespace="other",kind="pod"} 0
cleaneroperator_failed_resources{k8s_namespace="other",kind="testrun"} 0
`
		Expect(testutil.CollectAndCompare(FailedResourcesCollector{Reader: c}, strings.NewReader(expected))).To(Succeed())
	})
})

var _ = Describe("TestRun Controller and stuck TestRuns", func() {
	reconcile := func(stage string, age time.Duration) bool {
		ctx := context.Background()
		tr := testRunInStage("tr", stage)
		tr.CreationTimestamp = metav1.NewTime(time.Now().Add(-age))
		c := fake.NewClientBuilder().WithScheme(orphanScheme()).WithObjects(tr).Build()
		r := &TestRunReconciler{Client: c, Scheme: c.Scheme()}
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "tr"}})
		Expect(err).NotTo(HaveOccurred())
		err = c.Get(ctx, types.NamespacedName{Namespace: "default", Name: "tr"}, &k6iov1alpha1.TestRun{})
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

	It("keeps a TestRun that has started, however old", func() {
		Expect(reconcile("started", 48*time.Hour)).To(BeTrue())
	})
})

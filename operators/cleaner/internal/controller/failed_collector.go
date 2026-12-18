package controller

import (
	"context"
	"time"

	k6iov1alpha1 "github.com/grafana/k6-operator/api/v1alpha1"
	"github.com/prometheus/client_golang/prometheus"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// failedResourcesDesc is the number of TestRuns, Jobs and Pods of the k6
// tests that are in a failed state now, by namespace and kind: a TestRun in
// stage error, a Job with the Failed condition, a Pod in phase Failed. The
// cleaner deletes them once they are older than DeletionThreshold, so this
// shows the failures of about the last 15 minutes. Every namespace with one
// of these objects gets a value for each kind, also 0.
var failedResourcesDesc = prometheus.NewDesc(
	"cleaneroperator_failed_resources",
	"Number of TestRuns, Jobs and Pods of the k6 tests in a failed state, by namespace and kind.",
	[]string{"k8s_namespace", "kind"},
	nil,
)

// collectTimeout is how long one scrape may spend listing the objects.
const collectTimeout = 10 * time.Second

// FailedResourcesCollector counts the failed TestRuns, Jobs and Pods on each
// scrape, from the cache of the manager, so a scrape does not call the API
// server.
type FailedResourcesCollector struct {
	Reader client.Reader
}

// Describe implements prometheus.Collector.
func (c FailedResourcesCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- failedResourcesDesc
}

// Collect implements prometheus.Collector. A kind that cannot be listed is
// left out of the scrape and logged.
func (c FailedResourcesCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), collectTimeout)
	defer cancel()

	counts := map[string]map[string]int{} // kind -> namespace -> failed
	namespaces := map[string]bool{}
	count := func(kind, namespace string, labels map[string]string, failed bool) {
		if !hasTargetLabels(labels) {
			return
		}
		namespaces[namespace] = true
		if counts[kind] == nil {
			counts[kind] = map[string]int{}
		}
		if failed {
			counts[kind][namespace]++
		}
	}

	listed := map[string]bool{}
	var testRuns k6iov1alpha1.TestRunList
	if c.list(ctx, "testrun", &testRuns) {
		listed["testrun"] = true
		for _, t := range testRuns.Items {
			count("testrun", t.Namespace, t.Labels, t.Status.Stage == k6iov1alpha1.Stage("error"))
		}
	}
	var jobs batchv1.JobList
	if c.list(ctx, "job", &jobs) {
		listed["job"] = true
		for _, j := range jobs.Items {
			count("job", j.Namespace, j.Labels, jobFailed(j))
		}
	}
	var pods corev1.PodList
	if c.list(ctx, "pod", &pods) {
		listed["pod"] = true
		for _, p := range pods.Items {
			count("pod", p.Namespace, p.Labels, p.Status.Phase == corev1.PodFailed)
		}
	}

	for _, kind := range []string{"testrun", "job", "pod"} {
		if !listed[kind] {
			continue
		}
		for namespace := range namespaces {
			ch <- prometheus.MustNewConstMetric(failedResourcesDesc, prometheus.GaugeValue,
				float64(counts[kind][namespace]), namespace, kind)
		}
	}
}

func (c FailedResourcesCollector) list(ctx context.Context, kind string, list client.ObjectList) bool {
	if err := c.Reader.List(ctx, list); err != nil {
		logf.Log.WithName("failed-resources-collector").Error(err, "Could not list objects for the failed resources metric", "kind", kind)
		return false
	}
	return true
}

// jobFailed reports whether the Job has the Failed condition.
func jobFailed(job batchv1.Job) bool {
	for _, c := range job.Status.Conditions {
		if c.Type == batchv1.JobFailed && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

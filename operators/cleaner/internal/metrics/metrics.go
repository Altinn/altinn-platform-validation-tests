package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

var (
	TestRunDeletionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cleaneroperator_testrun_deletions_total",
			Help: "Total number of TestRun resources deleted by the cleaner operator.",
		},
		[]string{"k8s_namespace"},
	)

	// DeletionsTotal counts the objects the cleaner deleted that belonged to
	// a TestRun that had finished or was gone, by kind: service or
	// configmap.
	DeletionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cleaneroperator_orphan_deletions_total",
			Help: "Total number of Services and ConfigMaps of finished or deleted TestRuns deleted by the cleaner operator, by kind.",
		},
		[]string{"k8s_namespace", "kind"},
	)
)

func init() {
	metrics.Registry.MustRegister(
		TestRunDeletionsTotal,
		DeletionsTotal,
	)
}

package controller

import (
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

func CleanupPredicate() predicate.Predicate {
	return predicate.NewPredicateFuncs(func(obj client.Object) bool {
		labels := obj.GetLabels()
		return hasTargetLabels(labels)
	})
}

func hasTargetLabels(labels map[string]string) bool {
	if labels == nil {
		return false
	}

	// The ConfigMaps and TestRuns for the k6 tests only have the generated-by
	// label. testudo makes them, also in the CronJobs; the generator in
	// altinn-platform, which the ad-hoc breakpoint workflows still run,
	// writes k6-action-image.
	return labels[labelApp] == "k6" ||
		labels[labelGeneratedBy] == generatedByTestudo ||
		labels[labelGeneratedBy] == "k6-action-image"
}

// Labels the cleaner reads, and the values it looks for.
const (
	labelApp                 = "app"
	labelGeneratedBy         = "generated-by"
	labelGenerationTimestamp = "generation_timestamp"
	generatedByTestudo       = "testudo"
)

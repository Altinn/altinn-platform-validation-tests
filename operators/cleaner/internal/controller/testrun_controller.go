/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/operators/cleaner/internal/metrics"
	k6iov1alpha1 "github.com/grafana/k6-operator/api/v1alpha1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// TestRunReconciler reconciles a TestRun object
type TestRunReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=k6.io,resources=testruns,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=k6.io,resources=testruns/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=k6.io,resources=testruns/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the TestRun object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.3/pkg/reconcile
func (r *TestRunReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var testRun k6iov1alpha1.TestRun
	if err := r.Get(ctx, req.NamespacedName, &testRun); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		log.Error(err, "Unable to fetch TestRun", "namespace", req.Namespace, "name", req.Name)
		return ctrl.Result{}, err
	}

	elapsedTime := time.Since(testRun.CreationTimestamp.Time)

	if elapsedTime < DeletionThreshold {
		return ctrl.Result{
			RequeueAfter: DeletionThreshold - elapsedTime + time.Minute,
		}, nil
	}

	// Only TestRuns that have ended, successfully or not, are deleted. One
	// that the k6 operator has not started yet, or that is still running, is
	// checked again later.
	// One that has not started after StuckTestRunThreshold never will, for
	// example because its initializer Pod could not start, and is deleted
	// too. One that has started but not ended after MaxTestRunAge will not
	// end either: its runners are gone, but the k6 operator left it in
	// stage started or stopped.
	stuck := testRunNotStarted(testRun) && elapsedTime >= StuckTestRunThreshold
	if stuck {
		log.Info("Deleting TestRun that did not start", "name", testRun.Name, "stage", testRun.Status.Stage, "age", elapsedTime.Round(time.Minute).String())
	} else if !testRunFinished(testRun) && elapsedTime >= MaxTestRunAge {
		stuck = true
		log.Info("Deleting TestRun that did not end", "name", testRun.Name, "stage", testRun.Status.Stage, "age", elapsedTime.Round(time.Minute).String())
	}
	if !testRunFinished(testRun) && !stuck {
		log.V(1).Info("TestRun has not finished yet, checking it again later",
			"name", testRun.Name,
			"stage", testRun.Status.Stage,
		)

		return ctrl.Result{RequeueAfter: NotFinishedRequeueInterval}, nil
	}

	log.Info("Test run should be deleted", "name", testRun.Name)

	if err := r.Delete(ctx, &testRun); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		log.Error(err, "Unable to delete old testrun", "TestRun", testRun)
		return ctrl.Result{}, err
	}

	metrics.TestRunDeletionsTotal.
		WithLabelValues(testRun.Namespace).
		Inc()

	return ctrl.Result{}, nil
}

// testRunFinished reports whether the k6 operator has ended the TestRun:
// its stage is finished, or error when the test could not run. The stages
// before those (none yet, initialization, initialized, created, started and
// stopped) are not terminal.
func testRunFinished(testRun k6iov1alpha1.TestRun) bool {
	return testRun.Status.Stage == k6iov1alpha1.Stage("finished") ||
		testRun.Status.Stage == k6iov1alpha1.Stage("error")
}

// testRunNotStarted reports whether the k6 operator has not started the
// runners of the TestRun yet: it has no stage, or is in initialization,
// initialized or created.
func testRunNotStarted(testRun k6iov1alpha1.TestRun) bool {
	switch testRun.Status.Stage {
	case "", "initialization", "initialized", "created":
		return true
	}
	return false
}

// SetupWithManager sets up the controller with the Manager.
func (r *TestRunReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&k6iov1alpha1.TestRun{}).
		WithEventFilter(CleanupPredicate()).
		Complete(r)
}

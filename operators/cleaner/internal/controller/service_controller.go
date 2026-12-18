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
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// ServiceReconciler deletes the Services the k6 operator makes for the
// runners of a TestRun once the TestRun has finished or is gone. They are not
// deleted with the TestRun, and every Service in a namespace adds environment
// variables to each new Pod there, so thousands of them make the Pods fail to
// start with "argument list too long".
type ServiceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;delete

func (r *ServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var svc corev1.Service
	if err := r.Get(ctx, req.NamespacedName, &svc); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		log.Error(err, "Unable to fetch Service", "namespace", req.Namespace, "name", req.Name)
		return ctrl.Result{}, err
	}

	testRunName := ownerTestRun(svc.Labels)
	if testRunName == "" {
		// Not a Service of a TestRun, so it is left alone.
		return ctrl.Result{}, nil
	}

	elapsedTime := time.Since(svc.CreationTimestamp.Time)
	if elapsedTime < DeletionThreshold {
		return ctrl.Result{
			RequeueAfter: DeletionThreshold - elapsedTime + time.Minute,
		}, nil
	}

	gone, finished, err := testRunState(ctx, r.Client, svc.Namespace, testRunName)
	if err != nil {
		log.Error(err, "Unable to fetch TestRun", "namespace", svc.Namespace, "name", testRunName)
		return ctrl.Result{}, err
	}
	if !gone && !finished {
		log.V(1).Info("TestRun of Service has not finished yet, checking it again later",
			"name", svc.Name,
			"testrun", testRunName,
		)

		return ctrl.Result{RequeueAfter: NotFinishedRequeueInterval}, nil
	}

	log.Info("Deleting Service", "name", svc.Name, "testrun", testRunName, "testrunGone", gone)

	if err := r.Delete(ctx, &svc); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}

		log.Error(err, "Unable to delete Service", "name", svc.Name)
		return ctrl.Result{}, err
	}

	metrics.DeletionsTotal.WithLabelValues(svc.Namespace, "service").Inc()

	return ctrl.Result{}, nil
}

// ownerTestRun is the name of the TestRun an object belongs to: the k6_cr
// label the k6 operator sets, or else the uniq_name label testudo and the
// generator in altinn-platform set, which is the name of the TestRun too.
// Empty when it has neither.
func ownerTestRun(labels map[string]string) string {
	if name := labels["k6_cr"]; name != "" {
		return name
	}

	return labels["uniq_name"]
}

// testRunState reports whether the TestRun is gone, and whether it has
// finished.
func testRunState(ctx context.Context, c client.Client, namespace, name string) (gone, finished bool, err error) {
	var testRun k6iov1alpha1.TestRun
	if err := c.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, &testRun); err != nil {
		if apierrors.IsNotFound(err) {
			return true, false, nil
		}

		return false, false, err
	}

	return false, testRunFinished(testRun), nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Service{}).
		WithEventFilter(CleanupPredicate()).
		Complete(r)
}

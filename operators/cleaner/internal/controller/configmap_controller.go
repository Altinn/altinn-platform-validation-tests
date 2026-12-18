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
	"fmt"
	"strconv"
	"time"

	"github.com/Altinn/altinn-platform-validation-tests/operators/cleaner/internal/metrics"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// ConfigMapReconciler reconciles a ConfigMap object
type ConfigMapReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func getGenerationTime(cm corev1.ConfigMap) (time.Time, bool) {
	val, ok := cm.Labels["generation_timestamp"]
	if !ok || val == "" {
		return time.Time{}, false
	}

	ms, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return time.Time{}, false
	}

	t := time.Unix(0, ms*int64(time.Millisecond))
	return t, true
}

// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;delete
// +kubebuilder:rbac:groups="",resources=configmaps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=configmaps/finalizers,verbs=update

func (r *ConfigMapReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var cm corev1.ConfigMap
	if err := r.Get(ctx, req.NamespacedName, &cm); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "Unable to fetch ConfigMap", "namespace", req.Namespace, "name", req.Name)
		return ctrl.Result{}, err
	} else {
		ts, succ := getGenerationTime(cm)
		if !succ {
			// Does not have the label so skip it.
			return ctrl.Result{}, nil
		}

		// The ConfigMap holds the k6 archive of its TestRun, which is not
		// needed once the TestRun has finished or is gone.
		if testRunName := cm.Labels["uniq_name"]; testRunName != "" {
			elapsedTime := time.Since(cm.CreationTimestamp.Time)
			if elapsedTime < DeletionThreshold {
				return ctrl.Result{RequeueAfter: DeletionThreshold - elapsedTime + time.Minute}, nil
			}
			gone, finished, err := testRunState(ctx, r.Client, cm.Namespace, testRunName)
			if err != nil {
				log.Error(err, "Unable to fetch TestRun", "namespace", cm.Namespace, "name", testRunName)
				return ctrl.Result{}, err
			}
			if gone || finished {
				log.Info("Deleting ConfigMap", "name", cm.Name, "testrun", testRunName, "testrunGone", gone)
				if err := r.Delete(ctx, &cm); err != nil && !apierrors.IsNotFound(err) {
					log.Error(err, "Unable to delete ConfigMap", "name", cm.Name)
					return ctrl.Result{}, err
				}
				metrics.DeletionsTotal.WithLabelValues(cm.Namespace, "configmap").Inc()
				return ctrl.Result{}, nil
			}
			// The TestRun is still going, so it is looked at again later.
			return ctrl.Result{RequeueAfter: NotFinishedRequeueInterval}, nil
		}

		if ts.Before(time.Now().AddDate(0, -1, 0)) { // // 1 month ago
			log.Info(fmt.Sprintf("ConfigMap %s should be deleted", cm.Name))
			if err := r.Delete(ctx, &cm); err != nil {
				if apierrors.IsNotFound(err) {
					return ctrl.Result{}, nil
				}
				log.Error(err, "Unable to delete old ConfigMap", "ConfigMap", cm)
				return ctrl.Result{}, err
			}
		} else {
			// Requeue when this ConfigMap is due for deletion rather than
			// on a fixed interval. A fixed 30 day requeue lets a ConfigMap
			// that is nearly a month old survive for almost another month.
			return ctrl.Result{
				RequeueAfter: time.Until(ts.AddDate(0, 1, 0)) + time.Minute,
			}, nil
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ConfigMapReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.ConfigMap{}).
		WithEventFilter(CleanupPredicate()).
		Complete(r)
}

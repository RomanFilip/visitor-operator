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

	"github.com/prometheus/client_golang/prometheus"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	appsv1alpha1 "github.com/RomanFilip/visitor-operator/api/v1alpha1"
)

// VisitorCounterReconciler reconciles a VisitorCounter object
type VisitorCounterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

var (
	reconcileCount = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "visitor_operator_reconcile_total",
			Help: "Total number of reconciliations for VisitorCounter",
		},
	)
)

func init() {
	// Register custom metrics with the global prometheus registry
	metrics.Registry.MustRegister(reconcileCount)
}

// +kubebuilder:rbac:groups=apps.my.domain,resources=visitorcounters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.my.domain,resources=visitorcounters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.my.domain,resources=visitorcounters/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the VisitorCounter object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *VisitorCounterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = logf.FromContext(ctx)
	reconcileCount.Inc()

	// 1. Get the VisitorCounter Custom Resource
	visitor := &appsv1alpha1.VisitorCounter{}
	err := r.Get(ctx, req.NamespacedName, visitor)
	if err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 2. Define desire deployment
	deployment := r.deploymentForVisitorCounter(visitor)

	// 3. Set the Operator as the "Parent" (Owner)
	if err := ctrl.SetControllerReference(visitor, deployment, r.Scheme); err != nil {
		return ctrl.Result{}, err
	}

	// 4. Check if deployment already exists
	found := &appsv1.Deployment{}
	err = r.Get(ctx, types.NamespacedName{Name: deployment.Name, Namespace: deployment.Namespace}, found)

	if err != nil && errors.IsNotFound(err) {
		fmt.Println("Creating a new Deployment", "Namespace", deployment.Namespace, "Name", deployment.Name)
		err = r.Create(ctx, deployment)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	// 5. Update the deployment if the number of replicas is different from the desired state
	if *found.Spec.Replicas != *deployment.Spec.Replicas {
		found.Spec.Replicas = deployment.Spec.Replicas
		fmt.Println("Updating Deployment to match desired scale", "Size", *deployment.Spec.Replicas)
		err = r.Update(ctx, found)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *VisitorCounterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.VisitorCounter{}).
		Named("visitorcounter").
		Complete(r)
}

func (r *VisitorCounterReconciler) deploymentForVisitorCounter(v *appsv1alpha1.VisitorCounter) *appsv1.Deployment {
	ls := map[string]string{"app": "visitor-counter", "visitorcounter_cr": v.Name}
	replicas := v.Spec.Size

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      v.Name + "-deployment",
			Namespace: v.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: ls,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: ls,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Image:           v.Spec.Image,
						Name:            "visitor-counter",
						ImagePullPolicy: corev1.PullNever, // For kind
						Ports: []corev1.ContainerPort{{
							ContainerPort: 8080,
							Name:          "visitor",
						}},
						Env: []corev1.EnvVar{{
							Name:  "REDIS_URL",
							Value: "redis-service:6379",
						}},
					}},
				},
			},
		},
	}
}

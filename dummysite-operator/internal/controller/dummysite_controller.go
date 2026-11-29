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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	stablev1 "github.com/SadmanYasar/dummysite-operator/api/v1"
)

// DummySiteReconciler reconciles a DummySite object
type DummySiteReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=stable.dwk,resources=dummysites/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile ensures a Deployment and Service exist for each DummySite resource.
func (r *DummySiteReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var dummySite stablev1.DummySite
	if err := r.Get(ctx, req.NamespacedName, &dummySite); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	labels := map[string]string{
		"app":       "dummysite",
		"dummysite": dummySite.Name,
	}

	// 1. Ensure Deployment exists
	var dep appsv1.Deployment
	err := r.Get(ctx, req.NamespacedName, &dep)
	if apierrors.IsNotFound(err) {
		replicas := int32(1)
		dep = appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      dummySite.Name,
				Namespace: dummySite.Namespace,
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: &replicas,
				Selector: &metav1.LabelSelector{MatchLabels: labels},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{Labels: labels},
					Spec: corev1.PodSpec{
						Volumes: []corev1.Volume{{
							Name:         "html",
							VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
						}},
						InitContainers: []corev1.Container{{
							Name:  "fetch-site",
							Image: "curlimages/curl:latest",
							Command: []string{
								"sh", "-c",
								fmt.Sprintf("curl -sL '%s' -o /html/index.html", dummySite.Spec.WebsiteURL),
							},
							VolumeMounts: []corev1.VolumeMount{{
								Name:      "html",
								MountPath: "/html",
							}},
						}},
						Containers: []corev1.Container{{
							Name:  "nginx",
							Image: "nginx:alpine",
							Ports: []corev1.ContainerPort{{ContainerPort: 80}},
							VolumeMounts: []corev1.VolumeMount{{
								Name:      "html",
								MountPath: "/usr/share/nginx/html",
							}},
						}},
					},
				},
			},
		}
		if err := ctrl.SetControllerReference(&dummySite, &dep, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Creating Deployment for DummySite", "url", dummySite.Spec.WebsiteURL)
		if err := r.Create(ctx, &dep); err != nil {
			return ctrl.Result{}, err
		}
	} else if err != nil {
		return ctrl.Result{}, err
	}

	// 2. Ensure Service exists
	var svc corev1.Service
	err = r.Get(ctx, req.NamespacedName, &svc)
	if apierrors.IsNotFound(err) {
		svc = corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      dummySite.Name,
				Namespace: dummySite.Namespace,
			},
			Spec: corev1.ServiceSpec{
				Selector: labels,
				Ports: []corev1.ServicePort{{
					Port:       80,
					TargetPort: intstr.FromInt(80),
				}},
			},
		}
		if err := ctrl.SetControllerReference(&dummySite, &svc, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Creating Service for DummySite")
		if err := r.Create(ctx, &svc); err != nil {
			return ctrl.Result{}, err
		}
	} else if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *DummySiteReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&stablev1.DummySite{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("dummysite").
		Complete(r)
}

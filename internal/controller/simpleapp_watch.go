package controller

import (
	"context"

	cloudv1alpha1 "github.com/Leo-WANG17/pod-controller/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// Pod to SimpleApp Mapping
func (r *SimpleAppReconciler) mapPodToSimpleApp(
	ctx context.Context,
	obj client.Object,
) []reconcile.Request {

	// Step 1: Assert object is a Pod.
	pod, ok := obj.(*corev1.Pod)

	if !ok || pod == nil {
		return nil
	}

	// Step 2: Find the Pod's controller owner.
	podOwner := metav1.GetControllerOf(pod)

	if podOwner == nil ||
		podOwner.Kind != "ReplicaSet" ||
		podOwner.APIVersion != "apps/v1" {
		return nil
	}

	// Step 3: Retrieve and validate the ReplicaSet.
	replicaSet := &appsv1.ReplicaSet{}
	logger := log.FromContext(ctx)

	// Construct the NamespacedName.
	keyReplicaSet := types.NamespacedName{
		Namespace: pod.Namespace,
		Name:      podOwner.Name,
	}

	// Retrieve the ReplicaSet using r.Get().
	if err := r.Client.Get(
		ctx,
		keyReplicaSet,
		replicaSet,
	); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}

		logger.Error(err, "Failed to get ReplicaSet",
			"namespace", keyReplicaSet.Namespace,
			"name", keyReplicaSet.Name,
		)

		return nil
	}

	if replicaSet.UID != podOwner.UID {
		return nil
	}

	// Step 4: Retrieve and validate the Deployment.
	// Retrieve the ReplicaSet's controller owner.
	// Validate the OwnerReference.
	replicaSetOwner := metav1.GetControllerOf(replicaSet)

	if replicaSetOwner == nil ||
		replicaSetOwner.Kind != "Deployment" ||
		replicaSetOwner.APIVersion != "apps/v1" {
		return nil
	}

	deployment := &appsv1.Deployment{}

	keyDeployment := types.NamespacedName{
		Namespace: replicaSet.Namespace,
		Name:      replicaSetOwner.Name,
	}

	if err := r.Client.Get(
		ctx,
		keyDeployment,
		deployment,
	); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}

		logger.Error(err, "Failed to get Deployment",
			"namespace", keyDeployment.Namespace,
			"name", keyDeployment.Name,
		)

		return nil
	}

	if deployment.UID != replicaSetOwner.UID {
		return nil
	}

	// Step 5: Resolve and validate the SimpleApp owner.
	deploymentOwner := metav1.GetControllerOf(deployment)

	if deploymentOwner == nil ||
		deploymentOwner.Kind != "SimpleApp" ||
		deploymentOwner.APIVersion != cloudv1alpha1.GroupVersion.String() {
		return nil
	}

	app := &cloudv1alpha1.SimpleApp{}

	keyApp := types.NamespacedName{
		Namespace: deployment.Namespace,
		Name:      deploymentOwner.Name,
	}

	if err := r.Client.Get(
		ctx,
		keyApp,
		app,
	); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}

		logger.Error(err, "Failed to get SimpleApp",
			"namespace", keyApp.Namespace,
			"name", keyApp.Name,
		)

		return nil
	}

	if app.UID != deploymentOwner.UID {
		return nil
	}

	// Step 6: Construct the reconcile request.
	req := reconcile.Request{
		NamespacedName: keyApp,
	}

	return []reconcile.Request{req}
}

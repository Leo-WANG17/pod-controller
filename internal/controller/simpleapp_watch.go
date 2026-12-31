package controller

import (
	"context"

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
	controllerOwner := metav1.GetControllerOf(pod)

	if controllerOwner == nil ||
		controllerOwner.Kind != "ReplicaSet" ||
		controllerOwner.APIVersion != "apps/v1" {
		return nil
	}

	// Step 3: Retrieve and validate the ReplicaSet.
	replicaSet := &appsv1.ReplicaSet{}
	logger := log.FromContext(ctx)

	// Construct the NamespacedName.
	key := types.NamespacedName{
		Namespace: pod.Namespace,
		Name:      controllerOwner.Name,
	}

	// Retrieve the ReplicaSet using r.Get().
	if err := r.Client.Get(
		ctx,
		key,
		replicaSet,
	); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}

		logger.Error(err, "Failed to get ReplicaSet",
			"namespace", key.Namespace,
			"name", key.Name,
		)

		return nil
	}

	if replicaSet.UID != controllerOwner.UID {
		return nil
	}

	// Step 4: Retrieve and validate the Deployment.
	// Retrieve the ReplicaSet's controller owner.
	// Validate the OwnerReference.
	replicasetOwner := metav1.GetControllerOf(replicaSet)

	if replicasetOwner == nil ||
		replicasetOwner.Kind != "Deployment" ||
		replicasetOwner.APIVersion != "apps/v1" {
		return nil
	}

	deployment := &appsv1.Deployment{}

	keyDeployment := types.NamespacedName{
		Namespace: pod.Namespace,
		Name:      replicasetOwner.Name,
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

	if deployment.UID != replicasetOwner.UID {
		return nil
	}

	// Step 5: Resolve and validate the SimpleApp owner.

	// Step 6: Construct the reconcile request.
}

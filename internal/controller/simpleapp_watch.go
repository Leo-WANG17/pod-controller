package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func (r *SimpleAppReconciler) mapPodToSimpleApp(
	ctx context.Context,
	obj client.Object,
) []reconcile.Request {

	// Step 1: Assert object is a Pod.
	pod, ok := obj.(*corev1.Pod)

	if !ok {
		return nil
	}

	// Step 2: Find the Pod's controller owner.

	// Step 3: Retrieve and validate the ReplicaSet.

	// Step 4: Retrieve and validate the Deployment.

	// Step 5: Resolve and validate the SimpleApp owner.

	// Step 6: Construct the reconcile request.
}

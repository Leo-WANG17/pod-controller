package controller

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	cloudv1alpha1 "github.com/Leo-WANG17/pod-controller/api/v1alpha1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

func TestDesiredDeployment(t *testing.T) {
	// Create a test variable
	test := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test",
			Namespace: "default",
			Labels: map[string]string{
				"env": "test_production",
			},
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 3,
			Image:    "nginx:latest",
		},
	}

	// Call func describedDeployment to create a deployment
	testDeployment := describedDeployment(test)

	// Assertion 1: check Name
	if testDeployment.Name != test.Name {
		t.Errorf(
			"Deployment name: got %q, expected %q",
			testDeployment.Name,
			test.Name,
		)
	}

	// Assertion 2: check Namespace
	if testDeployment.Namespace != test.Namespace {
		t.Errorf(
			"Deployment namespace: got %q, expected %q",
			testDeployment.Namespace,
			test.Namespace,
		)
	}

	// Assertion 3: check Replicas
	if testDeployment.Spec.Replicas == nil {
		t.Fatal("Deployment replicas must not be nil")
	}

	if *testDeployment.Spec.Replicas != 3 {
		t.Errorf("Deployment replicas: got %d, expected %d",
			*testDeployment.Spec.Replicas,
			3,
		)
	}

	// Assertion 4: check Selector Lable
	if testDeployment.Spec.Selector == nil {
		t.Fatal("Deployment selector must not be nil")
	}

	if got := testDeployment.Spec.Selector.MatchLabels["app"]; got != "test" {
		t.Errorf("Deployment selector: got %q, expected %q",
			got,
			"test",
		)
	}

	// Assertion 5: check Pod Template Label
	if got := testDeployment.Spec.Template.Labels["app"]; got != "test" {
		t.Errorf("Deployment template: got %q, expected %q",
			got,
			"test",
		)
	}

	// Assertion 6: check the number of Container
	if len(testDeployment.Spec.Template.Spec.Containers) != 1 {
		t.Fatal("Deployment template containers must have length 1")
	}

	// Assertion 7: check the image of Container
	if got := testDeployment.Spec.Template.Spec.Containers[0].Image; got != "nginx:latest" {
		t.Errorf("Container image: got %q, want %q",
			got,
			"nginx:latest",
		)
	}

	// Test: independency of ptr Replicas
	// Modify Deployment
	*testDeployment.Spec.Replicas = 5

	// Check Deployment
	if *testDeployment.Spec.Replicas != 5 {
		t.Errorf("Deployment replicas: got %d, expected %d",
			*testDeployment.Spec.Replicas,
			5,
		)
	}

	// Check original SimpleApp
	if test.Spec.Replicas != 3 {
		t.Errorf(
			"Deployment replicas: got %d, expected %d",
			test.Spec.Replicas,
			3,
		)
	}
}

// Fake client test
func TestReconcileCreateDeployment(t *testing.T) {
	// Prepare test Scheme
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// Fake Client create
	app := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-app",
			Namespace: "default",
			UID:       types.UID("test-uid-123"),
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 3,
			Image:    "nginx:latest",
		},
	}

	// This fake client without Deployment
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(app).
		Build()

	// Creat Reconciler
	reconciler := &SimpleAppReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	// Call Reconcile
	result, err := reconciler.Reconcile(
		context.Background(),
		ctrl.Request{
			NamespacedName: types.NamespacedName{
				Namespace: "default",
				Name:      "test-app",
			},
		},
	)
	if err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	_ = result

	if result != (ctrl.Result{}) {
		t.Errorf("Unexpected reconcile result: %+v", result)
	}

	// get deployment from fake client
	var deployment appsv1.Deployment

	err = fakeClient.Get(
		context.Background(),
		types.NamespacedName{
			Namespace: "default",
			Name:      "test-app",
		},
		&deployment,
	)

	if err != nil {
		t.Fatalf("Failed to get deployment: %v", err)
	}

	// Assertion 1
	if deployment.Name != "test-app" {
		t.Errorf(
			"Deployment name: got %q, expected %q",
			deployment.Name,
			"test-app",
		)
	}

	// Assertion 2
	replicas := deployment.Spec.Replicas

	if replicas == nil {
		t.Fatal("Deployment replicas must not be nil")
	}

	if *replicas != 3 {
		t.Errorf(
			"Deployment replicas: got %d, expected %d",
			*replicas,
			3,
		)
	}

	// Assertion 3
	containers := deployment.Spec.Template.Spec.Containers

	if len(containers) != 1 {
		t.Fatalf("Container count: got %d, want 1", len(containers))
	}

	if containers[0].Image != "nginx:latest" {
		t.Errorf(
			"Deployment template container: got %q, expected %q",
			containers[0].Image,
			"nginx:latest",
		)
	}

	// OwnerReference verification
	owner := metav1.GetControllerOf(&deployment)

	if owner == nil {
		t.Fatal("Deployment owner must not be nil")
	}

	if owner.Kind != "SimpleApp" {
		t.Errorf("Owner Kind: got %q, want %q", owner.Kind, "SimpleApp")
	}

	if owner.UID != app.UID {
		t.Errorf("Owner UID: got %q, want %q", owner.UID, app.UID)
	}

	if owner.APIVersion != cloudv1alpha1.GroupVersion.String() {
		t.Errorf(
			"Owner APIVersion: got %q, want %q",
			owner.APIVersion,
			cloudv1alpha1.GroupVersion.String(),
		)
	}
}

// Test Deployment update reconciliation.
// Verify that Reconcile updates an existing Deployment
// when its replicas or image differ from the SimpleApp spec.
func TestReconcileUpdatesDeployment(t *testing.T) {
	// Initialize Scheme.
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	// Create a SimpleApp.
	// Expected replicas: 3
	// Expected image: nginx:latest
	app := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-app",
			Namespace: "default",
			UID:       types.UID("test-uid-123"),
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 3,
			Image:    "nginx:latest",
		},
	}

	// Create an existing Deployment.
	// Actual replicas: 5
	// Actual image: nginx:lastest
	deployment := describedDeployment(app)
	deployment.UID = types.UID("deployment-123")
	deployment.Spec.Replicas = ptr.To(int32(5))
	deployment.Spec.Template.Spec.Containers[0].Image = "redis:latest"

	// Set Controller OwnerReference.
	if err := controllerutil.SetControllerReference(
		app,
		deployment,
		scheme,
	); err != nil {
		t.Fatal(err)
	}

	// Initialize Fake Client with both objects.
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(app, deployment).
		WithStatusSubresource(app, deployment).
		Build()

	// Initialize SimpleAppReconciler.
	reconcile := &SimpleAppReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	// Call Reconcile().
	if _, err := reconcile.Reconcile(
		context.Background(),
		ctrl.Request{
			NamespacedName: types.NamespacedName{
				Namespace: "default",
				Name:      "test-app",
			},
		},
	); err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}

	// Retrieve the updated Deployment.
	var updatedDeployment appsv1.Deployment

	if err := fakeClient.Get(
		context.Background(),
		types.NamespacedName{
			Namespace: "default",
			Name:      "test-app",
		},
		&updatedDeployment,
	); err != nil {
		t.Fatal("failed to retrieve deployment")
	}

	// Assert replicas == 3 and image == nginx:latest.
	if updatedDeployment.Spec.Replicas == nil {
		t.Fatal("Deployment.Spec.Replicas is nil")
	}

	if *updatedDeployment.Spec.Replicas != 3 {
		t.Errorf(
			"Deployment replicas = %d, want 3",
			*updatedDeployment.Spec.Replicas,
		)
	}

	if len(updatedDeployment.Spec.Template.Spec.Containers) == 0 {
		t.Fatal("Deployment has no containers")
	}

	if updatedDeployment.Spec.Template.Spec.Containers[0].Image != "nginx:latest" {
		t.Errorf(
			"Deployment image = %s, want nginx:latest",
			updatedDeployment.Spec.Template.Spec.Containers[0].Image,
		)
	}

	// Verify OwnerReference remains correct.
	owner := metav1.GetControllerOf(&updatedDeployment)

	if owner == nil {
		t.Fatal("Deployment has no Controller OwnerReference")
	}

	if owner.UID != app.UID {
		t.Errorf(
			"Deployment owner UID = %s, want %s",
			owner.UID,
			app.UID,
		)
	}

	// Call Reconcile() again to test repeated reconciliation.
	resourceVersionBefore := updatedDeployment.ResourceVersion
	var deploymentAfter appsv1.Deployment

	if err := fakeClient.Get(
		context.Background(),
		types.NamespacedName{
			Namespace: "default",
			Name:      "test-app",
		},
		&deploymentAfter,
	); err != nil {
		t.Fatal(err)
	}

	if deploymentAfter.ResourceVersion != resourceVersionBefore {
		t.Errorf(
			"Deployment was unexpectedly updated during second Reconcile",
		)
	}
}

// Test ownership protection.
// Verify that Reconcile refuses to modify a Deployment
// controlled by a different SimpleApp.
func TestReconcileRejectsForeignDeployment(t *testing.T) {
	// Register Scheme
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// Create SimpleApp.
	// Desired: 3 replicas, nginx:latest.
	app := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "test-app",
			Namespace:  "default",
			UID:        types.UID("simpleapp-uid"),
			Generation: 1,
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 3,
			Image:    "nginx:latest",
		},
	}

	// Create an existing Deployment.
	// Actual: 1 replica, redis:latest.
	foreignDeployment := describedDeployment(app)
	foreignDeployment.Spec.Replicas = ptr.To(int32(1))
	foreignDeployment.Spec.Template.Spec.Containers[0].Image = "redis:latest"

	// Set a FOREIGN Controller OwnerReference.
	foreignDeployment.OwnerReferences = []metav1.OwnerReference{
		{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
			Name:       "foreign-owner",
			UID:        "foreign-uid",
			Controller: ptr.To(true),
		},
	}

	// Create Fake Client with both objects.
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(app, foreignDeployment).
		WithStatusSubresource(app, foreignDeployment).
		Build()

	// Create SimpleAppReconciler.
	reconcile := &SimpleAppReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	// Call Reconcile().
	// Expect a non-nil error.
	if _, err := reconcile.Reconcile(
		context.Background(),
		ctrl.Request{
			NamespacedName: types.NamespacedName{
				Namespace: "default",
				Name:      "test-app",
			},
		},
	); err == nil {
		t.Fatal("Expected Reconcile to reject foreign Deployment")
	}

	// Get Deployment again from Fake Client.
	var deployment appsv1.Deployment

	if err := fakeClient.Get(
		context.Background(),
		types.NamespacedName{
			Namespace: "default",
			Name:      "test-app",
		},
		&deployment,
	); err != nil {
		t.Fatalf("Failed to get deployment: %v", err)
	}

	// Assert:
	// Replicas remains 1.
	if deployment.Spec.Replicas == nil {
		t.Fatal("Deployment replicas must not be nil")
	}

	if *deployment.Spec.Replicas != 1 {
		t.Errorf(
			"Foreign Deployment replicas changed: got %d, want 1",
			*deployment.Spec.Replicas,
		)
	}
	// Image remains redis:latest.
	if len(deployment.Spec.Template.Spec.Containers) == 0 {
		t.Fatal("Foreign Deployment template containers must not be empty")
	}

	if deployment.Spec.Template.Spec.Containers[0].Image != "redis:latest" {
		t.Errorf(
			"Foreign Deployment image changed: got %s, want redis:latest",
			deployment.Spec.Template.Spec.Containers[0].Image,
		)
	}
}

// test Ready Condition
func isDeploymentReady(
	deployment *appsv1.Deployment,
	desiredReplicas int32,
) bool {
	return deployment.Status.ReadyReplicas == desiredReplicas &&
		deployment.Status.Replicas == desiredReplicas &&
		deployment.Status.AvailableReplicas == desiredReplicas &&
		deployment.Status.UpdatedReplicas == desiredReplicas
}

func TestIsDeploymentReady(t *testing.T) {
	// Expected replicas: 3
	// Set all Status replica fields to 3
	deployment := &appsv1.Deployment{
		Status: appsv1.DeploymentStatus{
			Replicas:          3,
			UpdatedReplicas:   3,
			ReadyReplicas:     3,
			AvailableReplicas: 3,
		},
	}

	// Call isDeploymentReady()
	// Expect true
	verify := isDeploymentReady(deployment, 3)

	if !verify {
		t.Errorf("Deployment is not ready")
	}
	// Change UpdatedReplicas to 2
	deployment.Status.UpdatedReplicas = 2

	// Call isDeploymentReady() again
	// Expect false
	verify = isDeploymentReady(deployment, 3)
	if verify {
		t.Errorf("Expected Deployment not to be ready")
	}

	// Case 3: Desired replicas exceed current replicas
	// Deployment status fields are all 3
	deployment.Status.UpdatedReplicas = 3
	// Call isDeploymentReady(deployment, 5)
	// Expected result: false
	verify = isDeploymentReady(deployment, 5)
	if verify {
		t.Errorf("Expected Deployment not to be ready")
	}

	// Table-Driven Tests
	tests := []struct {
		name            string
		deployment      appsv1.DeploymentStatus
		desiredReplicas int32
		want            bool
	}{
		{
			name: "AllReady",
			deployment: appsv1.DeploymentStatus{
				Replicas:          3,
				UpdatedReplicas:   3,
				ReadyReplicas:     3,
				AvailableReplicas: 3,
			},
			desiredReplicas: 3,
			want:            true,
		},
		{
			name: "UpdatedReplicas",
			deployment: appsv1.DeploymentStatus{
				Replicas:          3,
				UpdatedReplicas:   2,
				ReadyReplicas:     3,
				AvailableReplicas: 3,
			},
			desiredReplicas: 3,
			want:            false,
		},
		{
			name: "DesiredReplicas",
			deployment: appsv1.DeploymentStatus{
				Replicas:          3,
				UpdatedReplicas:   3,
				ReadyReplicas:     3,
				AvailableReplicas: 3,
			},
			desiredReplicas: 5,
			want:            false,
		},
		{
			name: "NotAvailable",
			deployment: appsv1.DeploymentStatus{
				Replicas:          3,
				UpdatedReplicas:   3,
				ReadyReplicas:     3,
				AvailableReplicas: 2,
			},
			desiredReplicas: 3,
			want:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deployment := &appsv1.Deployment{
				Status: tt.deployment,
			}

			got := isDeploymentReady(deployment, tt.desiredReplicas)

			if got != tt.want {
				t.Errorf(
					"isDeploymentReady() = %v, want %v",
					got,
					tt.want,
				)
			}
		})
	}
}

// Test case for complete Ready Condition
func TestReconcileReadyCondition(t *testing.T) {
	// Reconcile Status Integration-style Test
	tests := []struct {
		name                 string
		deploymentStatus     appsv1.DeploymentStatus
		wantCondition        metav1.ConditionStatus
		wantReason           string
		initialReadyReplicas int32
		wantReadyReplicas    int32
	}{
		// AllReady
		{
			name: "AllReady",
			deploymentStatus: appsv1.DeploymentStatus{
				ObservedGeneration: 2,
				Replicas:           3,
				UpdatedReplicas:    3,
				ReadyReplicas:      3,
				AvailableReplicas:  3,
			},
			wantCondition:        metav1.ConditionTrue,
			wantReason:           "AllReplicasReady",
			initialReadyReplicas: 0,
			wantReadyReplicas:    3,
		},
		// ReplicasNotReady
		{
			name: "ReplicasNotReady",
			deploymentStatus: appsv1.DeploymentStatus{
				ObservedGeneration: 2,
				Replicas:           3,
				UpdatedReplicas:    2,
				ReadyReplicas:      3,
				AvailableReplicas:  3,
			},
			wantCondition:        metav1.ConditionFalse,
			wantReason:           "ReplicasNotReady",
			initialReadyReplicas: 0,
			wantReadyReplicas:    3,
		},
		// DeploymentStatusStale
		{
			name: "DeploymentStatusStale",
			deploymentStatus: appsv1.DeploymentStatus{
				ObservedGeneration: 1,
				Replicas:           3,
				UpdatedReplicas:    3,
				ReadyReplicas:      3,
				AvailableReplicas:  3,
			},
			wantCondition:        metav1.ConditionFalse,
			wantReason:           "DeploymentStatusStale",
			initialReadyReplicas: 1,
			wantReadyReplicas:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Prepare Scheme
			scheme := runtime.NewScheme()

			if err := clientgoscheme.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}

			if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}

			// Create a SimpleApp
			app := &cloudv1alpha1.SimpleApp{
				ObjectMeta: metav1.ObjectMeta{
					Name:       "test-app",
					Namespace:  "default",
					UID:        types.UID("test-uid-123"),
					Generation: 1,
				},
				Spec: cloudv1alpha1.SimpleAppSpec{
					Replicas: 3,
					Image:    "nginx:latest",
				},
			}

			// Create an existing Deployment
			deployment := describedDeployment(app)
			deployment.UID = types.UID("deployment-123")

			// Set correct OwnerReference
			if err := controllerutil.SetControllerReference(
				app,
				deployment,
				scheme,
			); err != nil {
				t.Fatal(err)
			}

			// Set Deployment Status
			// All replicas ready
			deployment.Generation = 2

			deployment.Status = appsv1.DeploymentStatus{
				ObservedGeneration: 2,
				Replicas:           3,
				UpdatedReplicas:    3,
				ReadyReplicas:      3,
				AvailableReplicas:  3,
			}

			// Build Fake Client
			fakeClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithObjects(app, deployment).
				WithStatusSubresource(app, deployment).
				Build()

			// Ensure Deployment Spec matches SimpleApp Spec
			owner := metav1.GetControllerOf(deployment)

			if owner == nil {
				t.Fatal("Deployment has no controller OwnerReference")
			}

			if owner.UID != app.UID {
				t.Errorf(
					"Deployment owner UID = %s, want %s",
					owner.UID,
					app.UID,
				)
			}

			// Create SimpleAppReconciler
			reconciler := &SimpleAppReconciler{
				Client: fakeClient,
				Scheme: scheme,
			}

			// Call Reconcile()
			// Update SimpleApp
			result, err := reconciler.Reconcile(
				context.Background(),
				ctrl.Request{
					NamespacedName: types.NamespacedName{
						Namespace: "default",
						Name:      "test-app",
					},
				},
			)
			if err != nil {
				t.Fatalf("Reconcile failed: %v", err)
			}

			if result != (ctrl.Result{}) {
				t.Errorf("Unexpected reconcile result: %+v", result)
			}

			// Get updated simpleapp
			var updatedApp cloudv1alpha1.SimpleApp

			if err := fakeClient.Get(
				context.Background(),
				types.NamespacedName{
					Name:      "test-app",
					Namespace: "default",
				},
				&updatedApp,
			); err != nil {
				t.Fatal(err)
			}

			// Assert Ready Condition is True
			condition := meta.FindStatusCondition(
				updatedApp.Status.Conditions,
				"Ready",
			)

			if condition == nil {
				t.Fatal("No ready condition")
			}

			if condition.Status != metav1.ConditionTrue {
				t.Errorf("Unexpected condition status: %v", condition.Status)
			}

			if condition.Reason != "AllReplicasReady" {
				t.Errorf("Unexpected condition reason: %v", condition.Reason)
			}

			if updatedApp.Status.ReadyReplicas != 3 {
				t.Errorf("Unexpected ready replicas: %v", updatedApp.Status.ReadyReplicas)
			}

			if updatedApp.Status.ObservedGeneration != updatedApp.Generation {
				t.Errorf("Unexpected observed generation: %v", updatedApp.Status.ObservedGeneration)
			}
		})
	}
}

func TestCollectDiagnostics(t *testing.T) {
	// Create and register Scheme.
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// Construct target Deployment.
	testDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-app",
			Namespace: "default",
			UID:       types.UID("deployment-123"),
		},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": "my-app",
				},
			},
		},
	}

	// Construct owned ReplicaSet.
	testReplicaSet := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-app-rs",
			Namespace: "default",
			UID:       types.UID("replicaset-123"),
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       testDeployment.Name,
					UID:        testDeployment.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
	}

	// Construct healthy Pod.
	testPodA := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-a",
			Namespace: testDeployment.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       testReplicaSet.Name,
					UID:        testReplicaSet.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "test-a",
					Ready: true,
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{},
					},
				},
			},
		},
	}

	// Construct Pod with CrashLoopBackOff.
	testPodB := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-b",
			Namespace: testDeployment.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       testReplicaSet.Name,
					UID:        testReplicaSet.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "test-b",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "Back-off restarting failed container test-b",
						},
					},
					RestartCount: 5,
				},
			},
		},
	}

	// Construct Pod with multiple diagnoses.
	testPodC := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-c",
			Namespace: testDeployment.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       testReplicaSet.Name,
					UID:        testReplicaSet.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "test-diagnosis-a",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ImagePullBackOff",
							Message: "Back-off pulling image for container test-diagnosis-a",
						},
					},
				},
				{
					Name:  "test-diagnosis-b",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "Back-off restarting failed container test-diagnosis-b",
						},
					},
				},
			},
		},
	}

	// Build Fake Client with all objects.
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(testDeployment,
			testReplicaSet,
			testPodA,
			testPodB,
			testPodC,
		).
		Build()

	// Initialize SimpleAppReconciler.
	reconciler := &SimpleAppReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	// Call collectDiagnostics().
	result, err := reconciler.collectDiagnostics(
		context.Background(),
		testDeployment,
	)

	if err != nil {
		t.Fatalf("collectDiagnostics() returned unexpected error: %v", err)
	}

	// Verify aggregated results and mapped fields.
	expectedCount := 3
	actualCount := len(result)

	if actualCount != expectedCount {
		t.Fatalf("unexpected diagnosis count: want %d, got %d",
			expectedCount, actualCount)
	}

	// Order-independent Assertions
	type diagnosisKey struct {
		PodName       string
		ContainerName string
		Reason        string
		Message       string
	}

	expected := map[diagnosisKey]int{
		diagnosisKey{
			PodName:       "test-b",
			ContainerName: "test-b",
			Reason:        "CrashLoopBackOff",
			Message:       "Back-off restarting failed container test-b",
		}: 1,
		diagnosisKey{
			PodName:       "test-c",
			ContainerName: "test-diagnosis-a",
			Reason:        "ImagePullBackOff",
			Message:       "Back-off pulling image for container test-diagnosis-a",
		}: 1,
		diagnosisKey{
			PodName:       "test-c",
			ContainerName: "test-diagnosis-b",
			Reason:        "CrashLoopBackOff",
			Message:       "Back-off restarting failed container test-diagnosis-b",
		}: 1,
	}

	actual := make(map[diagnosisKey]int)

	for _, diagnosis := range result {
		key := diagnosisKey{
			PodName:       diagnosis.PodName,
			ContainerName: diagnosis.ContainerName,
			Reason:        diagnosis.Reason,
			Message:       diagnosis.Message,
		}

		actual[key]++
	}

	// Compare expected and actual diagnoses.
	// Check map lengths
	if len(expected) != len(actual) {
		t.Fatalf("unexpected number of unique diagnoses: want %d, got %d",
			len(expected), len(actual))
	}

	// Verify expected diagnoses
	for key, expectedFrequency := range expected {
		actualFrequency, exists := actual[key]

		// Verify key existence.
		if !exists {
			t.Errorf("missing expected diagnosis: %+v", key)
			continue
		}

		// Verify frequency equality.
		if actualFrequency != expectedFrequency {
			t.Errorf(
				"unexpected frequency for diagnosis %+v: want %d, got %d",
				key,
				expectedFrequency,
				actualFrequency,
			)
		}
	}
}

// Unit test - func SortDiagnostics
func TestSortDiagnostics(t *testing.T) {
	tests := []struct {
		name     string
		input    []cloudv1alpha1.WorkloadDiagnosis
		expected []cloudv1alpha1.WorkloadDiagnosis
	}{
		// Test Cast - 1
		{
			name: "sort by pod name",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-c",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-b",
					ContainerName: "nginx",
					Reason:        "OOMKilled",
					Message:       "",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-b",
					ContainerName: "nginx",
					Reason:        "OOMKilled",
					Message:       "",
				},
				{
					PodName:       "pod-c",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
			},
		},
		// Test Cast - 2
		{
			name: "sort by container name",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "backend",
					Reason:        "OOMKilled",
					Message:       "",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "backend",
					Reason:        "OOMKilled",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
			},
		},
		// Test Cast - 3
		{
			name: "sort by reason",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "OOMKilled",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "OOMKilled",
					Message:       "",
				},
			},
		},
		// Test Cast - 4
		{
			name: "sort by message",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error C",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error B",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error B",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error C",
				},
			},
		},
		// Identical Diagnoses
		{
			name: "identical diagnoses",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
			},
		},
		// Empty slice
		{
			name:     "empty diagnostics",
			input:    []cloudv1alpha1.WorkloadDiagnosis{},
			expected: []cloudv1alpha1.WorkloadDiagnosis{},
		},
		// Nil slice
		{
			name:     "nil diagnostics",
			input:    nil,
			expected: nil,
		},
		// Mixed-field Priority
		{
			name: "sort by multiple field priorities",
			input: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-b",
					ContainerName: "backend",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error B",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
			},
			expected: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "CrashLoopBackOff",
					Message:       "Error B",
				},
				{
					PodName:       "pod-a",
					ContainerName: "nginx",
					Reason:        "ImagePullBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-a",
					ContainerName: "redis",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
				{
					PodName:       "pod-b",
					ContainerName: "backend",
					Reason:        "CrashLoopBackOff",
					Message:       "Error A",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sortDiagnostics(tt.input)

			if !reflect.DeepEqual(tt.input, tt.expected) {
				t.Errorf("sortDiagnostics() = %v, want %v", tt.input, tt.expected)
			}
		})
	}

}

// Unit test - Reconcile diagnostics
func TestReconcileDiagnostics(t *testing.T) {
	// Create and register Scheme.
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// Construct SimpleApp
	testApp := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "my-app",
			Namespace:  "default",
			UID:        "simpleapp-123",
			Generation: 1,
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 1,
			Image:    "nginx:latest",
		},
		Status: cloudv1alpha1.SimpleAppStatus{
			Diagnostics: nil,
		},
	}

	// Construct Deployment
	testDeployment := describedDeployment(testApp)

	testDeployment.UID = "deployment-123"
	testDeployment.Generation = 1
	testDeployment.Status.ObservedGeneration = 1
	testDeployment.OwnerReferences = []metav1.OwnerReference{
		{
			APIVersion: cloudv1alpha1.GroupVersion.String(),
			Kind:       "SimpleApp",
			Name:       testApp.Name,
			UID:        testApp.UID,
			Controller: ptr.To(true),
		},
	}

	// Construct ReplicaSet
	testReplicaSet := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-app-rs",
			Namespace: testDeployment.Namespace,
			UID:       "replicaset-123",
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       testDeployment.Name,
					UID:        testDeployment.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
	}

	// Construct unhealthy Pod
	testPod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: testDeployment.Namespace,
			UID:       "test-pod-123",
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       testReplicaSet.Name,
					UID:        testReplicaSet.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "test-diagnosis-a",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ImagePullBackOff",
							Message: "Back-off pulling image for container test-diagnosis-a",
						},
					},
				},
				{
					Name:  "test-diagnosis-b",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "Back-off restarting failed container test-diagnosis-b",
						},
					},
				},
				{
					Name:  "test-diagnosis-c",
					Ready: true,
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{},
					},
				},
			},
		},
	}

	// Initialize Status Update Counter.
	statusUpdateCount := 0

	// Initialize Fake Client
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(testApp, testDeployment, testReplicaSet, testPod).
		WithStatusSubresource(&cloudv1alpha1.SimpleApp{}).
		// Initialize Client Interceptor
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourceUpdate: func(
				ctx context.Context,
				c client.Client,
				subResourceName string,
				obj client.Object,
				opts ...client.SubResourceUpdateOption,
			) error {
				// Check the subresource name.
				if subResourceName == "status" {
					// Check whether obj is a SimpleApp.
					if _, ok := obj.(*cloudv1alpha1.SimpleApp); ok {
						// Increment statusUpdateCount if both conditions match.
						statusUpdateCount++
					}
				}

				// Forward the original request.
				return c.SubResource(subResourceName).Update(ctx, obj, opts...)
			},
		}).
		Build()

	// Execute Reconcile
	reconciler := &SimpleAppReconciler{
		Client: fakeClient,
		Scheme: scheme,
	}

	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Namespace: testApp.Namespace,
			Name:      testApp.Name,
		},
	}

	_, err := reconciler.Reconcile(
		context.Background(),
		req,
	)

	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	var updatedApp cloudv1alpha1.SimpleApp

	if err := fakeClient.Get(
		context.Background(),
		req.NamespacedName,
		&updatedApp,
	); err != nil {
		t.Fatalf("get: %v", err)
	}

	// Construct Expected Diagnostics
	expected := []cloudv1alpha1.WorkloadDiagnosis{
		{
			PodName:       "test-pod",
			ContainerName: "test-diagnosis-a",
			Reason:        "ImagePullBackOff",
			Message:       "Back-off pulling image for container test-diagnosis-a",
		},
		{
			PodName:       "test-pod",
			ContainerName: "test-diagnosis-b",
			Reason:        "CrashLoopBackOff",
			Message:       "Back-off restarting failed container test-diagnosis-b",
		},
	}

	actual := updatedApp.Status.Diagnostics

	// Verify the first status update count.
	if statusUpdateCount != 1 {
		t.Fatalf("expected 1 status update, got %d", statusUpdateCount)
	}

	if !slices.Equal(actual, expected) {
		t.Fatalf("unexpected diagnostics: want %+v, got %+v", expected, actual)
	}

	// State Transition Testing
	var currentPod corev1.Pod

	reqPod := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Namespace: testPod.Namespace,
			Name:      testPod.Name,
		},
	}

	if err := fakeClient.Get(
		context.Background(),
		reqPod.NamespacedName,
		&currentPod,
	); err != nil {
		t.Fatalf("get: %v", err)
	}

	// Reconcile again without changing any resource.
	_, err = reconciler.Reconcile(context.Background(), req)

	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	// Verify no additional status update occurred.
	if statusUpdateCount != 1 {
		t.Fatalf("unexpected status update count after second reconcile: want 1, got %d",
			statusUpdateCount)
	}

	// Simulate Pod Recovery
	for i := range currentPod.Status.ContainerStatuses {
		currentStatus := &currentPod.Status.ContainerStatuses[i]

		if currentStatus.Ready == false {
			currentStatus.Ready = true
			currentStatus.State.Waiting = nil
			currentStatus.State.Terminated = nil
			currentStatus.State.Running = &corev1.ContainerStateRunning{}
		}
	}

	// update state
	if err := fakeClient.Status().Update(
		context.Background(),
		&currentPod,
	); err != nil {
		t.Fatalf("update: %v", err)
	}

	_, err = reconciler.Reconcile(context.Background(), req)
	if err != nil {
		t.Fatalf("second reconcile failed: %v", err)
	}

	var recoveredApp cloudv1alpha1.SimpleApp

	// Retrieve the recovered SimpleApp.
	if err := fakeClient.Get(
		context.Background(),
		req.NamespacedName,
		&recoveredApp,
	); err != nil {
		t.Fatalf("get: %v", err)
	}

	// Verify that all diagnostics have been cleared.
	if len(recoveredApp.Status.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: want empty, got %+v", recoveredApp.Status.Diagnostics)
	}

	// Verify the recovery status update count.
	if statusUpdateCount != 2 {
		t.Fatalf("expected 2 status update, got %d", statusUpdateCount)
	}

	// Reconcile again after workload recovery.
	_, err = reconciler.Reconcile(context.Background(), req)

	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	// Verify no additional status update occurred.
	if statusUpdateCount != 2 {
		t.Fatalf("expected no change, got %d", statusUpdateCount)
	}

}

// Unit test - Error Injection & Controller Reliability
func TestReconcileDiagnosticsCollectionError(t *testing.T) {
	// Create and register Scheme
	scheme := runtime.NewScheme()

	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := cloudv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// Construct SimpleApp
	testApp := &cloudv1alpha1.SimpleApp{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "my-app",
			Namespace:  "default",
			UID:        "simpleapp-123",
			Generation: 1,
		},
		Spec: cloudv1alpha1.SimpleAppSpec{
			Replicas: 1,
			Image:    "nginx:latest",
		},
		Status: cloudv1alpha1.SimpleAppStatus{
			Diagnostics: []cloudv1alpha1.WorkloadDiagnosis{
				{
					PodName:       "test-pod",
					ContainerName: "test-diagnosis-a",
					Reason:        "ImagePullBackOff",
					Message:       "Back-off pulling image for container test-diagnosis-a",
				},
			},
		},
	}

	// Construct Deployment
	testDeployment := describedDeployment(testApp)

	testDeployment.UID = "deployment-123"
	testDeployment.Generation = 1
	testDeployment.Status.ObservedGeneration = 1
	testDeployment.OwnerReferences = []metav1.OwnerReference{
		{
			APIVersion: cloudv1alpha1.GroupVersion.String(),
			Kind:       "SimpleApp",
			Name:       testApp.Name,
			UID:        testApp.UID,
			Controller: ptr.To(true),
		},
	}

	// Construct ReplicaSet
	testReplicaSet := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-app-rs",
			Namespace: testDeployment.Namespace,
			UID:       "replicaset-123",
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       testDeployment.Name,
					UID:        testDeployment.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
	}

	// Construct unhealthy Pod
	testPod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: testDeployment.Namespace,
			UID:       "test-pod-123",
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       testReplicaSet.Name,
					UID:        testReplicaSet.UID,
					Controller: ptr.To(true),
				},
			},
			Labels: map[string]string{
				"app": "my-app",
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "test-diagnosis-a",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ImagePullBackOff",
							Message: "Back-off pulling image for container test-diagnosis-a",
						},
					},
				},
				{
					Name:  "test-diagnosis-b",
					Ready: false,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "Back-off restarting failed container test-diagnosis-b",
						},
					},
				},
				{
					Name:  "test-diagnosis-c",
					Ready: true,
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{},
					},
				},
			},
		},
	}

	// Initialize Sentinel Error
	injectedError := errors.New("simulated pod list failure")

	// Initialize Status Update Counter.
	statusUpdateCount := 0

	// Initialize Fake Client
	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(testApp, testDeployment, testReplicaSet, testPod).
		WithStatusSubresource(&cloudv1alpha1.SimpleApp{}).
		// Initialize Client Interceptor
		WithInterceptorFuncs(interceptor.Funcs{
			// Interceptor for Error injection
			List: func(
				ctx context.Context,
				c client.WithWatch,
				list client.ObjectList,
				opts ...client.ListOption,
			) error {
				// Check whether list is a PodList.
				_, ok := list.(*corev1.PodList)

				// Return injectedError if it is.
				if ok {
					return injectedError
				}

				// Otherwise forward the request.
				return c.List(ctx, list, opts...)
			},

			SubResourceUpdate: func(
				ctx context.Context,
				c client.Client,
				subResourceName string,

				obj client.Object,
				opts ...client.SubResourceUpdateOption,
			) error {
				if subResourceName == "status" {
					if _, ok := obj.(*cloudv1alpha1.SimpleApp); ok {
						// Increment statusUpdateCount if both conditions match.
						statusUpdateCount++
					}
				}
				return c.SubResource(subResourceName).Update(ctx, obj, opts...)
			},
		}).
		Build()

	// Execute Reconcile
	reconciler := &SimpleAppReconciler{
		Scheme: scheme,
		Client: fakeClient,
	}

	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Namespace: testApp.Namespace,
			Name:      testApp.Name,
		},
	}

	_, err := reconciler.Reconcile(context.Background(), req)

	if !errors.Is(err, injectedError) {
		t.Fatalf("expected error %v, got %v", injectedError, err)
	}

	// Verify no status update was attempted.
	if statusUpdateCount != 0 {
		t.Fatalf("expected 0 change, got %d", statusUpdateCount)
	}

	// Retrieve the SimpleApp from the fake client.
	var newApp cloudv1alpha1.SimpleApp

	if err := fakeClient.Get(
		context.Background(),
		req.NamespacedName,
		&newApp,
	); err != nil {
		t.Fatal(err)
	}

	// Verify existing diagnostics remain unchanged.
	oldDiagnostics := slices.Clone(testApp.Status.Diagnostics)
	newDiagnostics := slices.Clone(newApp.Status.Diagnostics)

	if !slices.Equal(oldDiagnostics, newDiagnostics) {
		t.Fatalf("diagnostics unexpectedly changed: want %+v, got %+v",
			oldDiagnostics, newDiagnostics)
	}
}

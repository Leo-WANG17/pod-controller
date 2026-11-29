package workload

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDiagnosePodMultipleContainers(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "my-app-test",
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "backend",
					Ready: true,
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{},
					},
				},
				{
					Name: "worker",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CrashLoopBackOff",
						},
					},
				},
				{
					Name: "sidecar",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "ImagePullBackOff",
						},
					},
				},
			},
		},
	}

	diagnoses := DiagnosePod(pod)

	// Verify that exactly 2 diagnoses were returned.
	if len(diagnoses) != 2 {
		t.Fatalf("expected 2 diagnoses, got %d", len(diagnoses))
	}

	foundWorker := false
	foundSidecar := false

	// Verify worker has CrashLoopBackOff.
	for _, diagnosis := range diagnoses {
		if diagnosis.PodName != "my-app-test" {
			t.Errorf(
				"expected PodName my-app-test, got %s",
				diagnosis.PodName,
			)
		}

		switch diagnosis.ContainerName {
		case "worker":
			foundWorker = true

			if diagnosis.Reason != "CrashLoopBackOff" {
				t.Errorf(
					"worker: expected CrashLoopBackOff, got %s",
					diagnosis.Reason,
				)
			}

		case "sidecar":
			foundSidecar = true

			if diagnosis.Reason != "ImagePullBackOff" {
				t.Errorf(
					"sidecar: expected ImagePullBackOff, got %s",
					diagnosis.Reason,
				)
			}

		default:
			t.Errorf(
				"unexpected diagnosis for container %s",
				diagnosis.ContainerName,
			)
		}
	}

	if !foundWorker {
		t.Error("expected diagnosis for worker")
	}

	if !foundSidecar {
		t.Error("expected diagnosis for sidecar")
	}
}

func TestDiagnosePodUnschedulable(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "pending-pod",
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
			Conditions: []corev1.PodCondition{
				{
					Type:    corev1.PodScheduled,
					Status:  corev1.ConditionFalse,
					Reason:  corev1.PodReasonUnschedulable,
					Message: "0/1 nodes are available: node affinity mismatch",
				},
			},
		},
	}

	diagnoses := DiagnosePod(pod)

	// Verify len(diagnoses) == 1
	if len(diagnoses) != 1 {
		t.Fatalf("expected 1 diagnosis, got %d", len(diagnoses))
	}
	// Verify Reason == "Unschedulable"
	if diagnoses[0].Reason != corev1.PodReasonUnschedulable {
		t.Fatalf("expected PodReasonUnschedulable, got %s", diagnoses[0].Reason)
	}
	// Verify PodName == "pending-pod"
	if diagnoses[0].PodName != "pending-pod" {
		t.Fatalf("expected pending-pod, got %s", diagnoses[0].PodName)
	}
	// Verify ContainerName == ""
	if diagnoses[0].ContainerName != "" {
		t.Fatalf("expected empty diagnosis, got %s", diagnoses[0].ContainerName)
	}
	// Verify Message is preserved
	expectedMessage := "0/1 nodes are available: node affinity mismatch"

	if diagnoses[0].Message != expectedMessage {
		t.Fatalf("expected message %q, got %q",
			expectedMessage,
			diagnoses[0].Message,
		)
	}
}

func TestDiagnosePodReadiness(t *testing.T) {
	// Construct Pod with Running container, Ready=false.
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "not-ready-pod",
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "backend",
					Ready: false,
					State: corev1.ContainerState{
						Running: &corev1.ContainerStateRunning{},
					},
				},
			},
		},
	}
	// Call DiagnosePod().
	diagnoses := DiagnosePod(pod)

	// Verify exactly one diagnosis.
	if len(diagnoses) != 1 {
		t.Fatalf("expected 1 diagnosis, got %d", len(diagnoses))
	}

	// Verify Reason == "ContainerNotReady".
	if diagnoses[0].Reason != "ContainerNotReady" {
		t.Errorf("expected ContainerNotReady, got %s", diagnoses[0].Reason)
	}

	if diagnoses[0].ContainerName != "backend" {
		t.Errorf("expected backend, got %s", diagnoses[0].ContainerName)
	}

	if diagnoses[0].PodName != "not-ready-pod" {
		t.Errorf("expected not-ready-pod, got %s", diagnoses[0].PodName)
	}
}

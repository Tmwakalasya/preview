package preview

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestIsRolloutComplete(t *testing.T) {
	tests := []struct {
		name   string
		status RolloutStatus
		want   bool
	}{
		{
			name:   "single replica available",
			status: RolloutStatus{DesiredReplicas: 1, UpdatedReplicas: 1, AvailableReplicas: 1, TotalReplicas: 1},
			want:   true,
		},
		{
			name:   "all five replicas updated and available",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 5},
			want:   true,
		},
		{
			name: "all replicas available for the current generation",
			status: RolloutStatus{
				DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 5,
				DesiredGeneration: 4, ObservedGeneration: 4,
			},
			want: true,
		},
		{
			// The image changed, but the controller still reports counts for generation 4.
			name: "all replicas available for the previous generation",
			status: RolloutStatus{
				DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 5,
				DesiredGeneration: 5, ObservedGeneration: 4,
			},
			want: false,
		},
		{
			name:   "old replicas still serving",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 3, AvailableReplicas: 5, TotalReplicas: 5},
			want:   false,
		},
		{
			name:   "one updated replica still starting",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 4, TotalReplicas: 5},
			want:   false,
		},
		{
			// Four new pods and one old pod are available while the fifth new pod starts.
			name:   "old replica masks an unavailable replacement",
			status: RolloutStatus{DesiredReplicas: 5, UpdatedReplicas: 5, AvailableReplicas: 5, TotalReplicas: 6},
			want:   false,
		},
		{
			name:   "scaled to zero",
			status: RolloutStatus{},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRolloutComplete(tt.status); got != tt.want {
				t.Errorf("isRolloutComplete(%+v) = %t, want %t", tt.status, got, tt.want)
			}
		})
	}
}

func TestNewKubernetesClient(t *testing.T) {
	const kubeconfig = `apiVersion: v1
kind: Config
current-context: dev
contexts:
- name: dev
  context:
    cluster: local
- name: review
  context:
    cluster: previews
clusters:
- name: local
  cluster:
    server: https://local.example.test
- name: previews
  cluster:
    server: https://previews.example.test
`
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(kubeconfig), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", path)

	for _, tt := range []struct {
		contextName string
		wantHost    string
	}{
		{"review", "previews.example.test"},
		{"", "local.example.test"},
	} {
		client, err := newKubernetesClient(tt.contextName)
		if err != nil {
			t.Fatal(err)
		}
		// Inspect the request URL without sending it to a cluster.
		host := client.AppsV1().RESTClient().Get().URL().Host
		if host != tt.wantHost {
			t.Errorf("context %q selected %q, want %q", tt.contextName, host, tt.wantHost)
		}
	}

	if _, err := newKubernetesClient("missing"); err == nil {
		t.Error("expected an error for an unknown context")
	}
}

func TestFetchRolloutStatus(t *testing.T) {
	desired := int32(5)
	client := fake.NewClientset(&appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Namespace: "preview-pr-73", Name: "api", Generation: 8},
		Spec:       appsv1.DeploymentSpec{Replicas: &desired},
		Status: appsv1.DeploymentStatus{
			Replicas:           6,
			UpdatedReplicas:    2,
			ReadyReplicas:      4,
			AvailableReplicas:  3,
			ObservedGeneration: 7,
		},
	})

	got, err := fetchRolloutStatus(t.Context(), client, "preview-pr-73", "api")
	if err != nil {
		t.Fatal(err)
	}
	want := RolloutStatus{
		DesiredReplicas:    5,
		TotalReplicas:      6,
		UpdatedReplicas:    2,
		AvailableReplicas:  3,
		DesiredGeneration:  8,
		ObservedGeneration: 7,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFetchRolloutStatusDesiredReplicas(t *testing.T) {
	zero := int32(0)
	for _, tt := range []struct {
		name     string
		replicas *int32
		want     int32
	}{
		{"omitted defaults to one", nil, 1},
		{"explicit zero stays zero", &zero, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := fake.NewClientset(&appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Namespace: "preview-pr-42", Name: "web"},
				Spec:       appsv1.DeploymentSpec{Replicas: tt.replicas},
			})
			got, err := fetchRolloutStatus(t.Context(), client, "preview-pr-42", "web")
			if err != nil {
				t.Fatal(err)
			}
			if got.DesiredReplicas != tt.want {
				t.Errorf("DesiredReplicas = %d, want %d", got.DesiredReplicas, tt.want)
			}
		})
	}
}

func TestFetchRolloutStatusMissing(t *testing.T) {
	_, err := fetchRolloutStatus(t.Context(), fake.NewClientset(), "preview-pr-42", "web")
	if !apierrors.IsNotFound(err) {
		t.Fatalf("got %v, want a Kubernetes NotFound error", err)
	}
}

func TestFetchRolloutStatusAPIFailure(t *testing.T) {
	client := fake.NewClientset()
	unreachable := errors.New("cluster unreachable")
	client.PrependReactor("get", "deployments", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, unreachable
	})
	_, err := fetchRolloutStatus(t.Context(), client, "preview-pr-42", "web")
	if !errors.Is(err, unreachable) || apierrors.IsNotFound(err) {
		t.Fatalf("got %v, want the original API failure", err)
	}
}

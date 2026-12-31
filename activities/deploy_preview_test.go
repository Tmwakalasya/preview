package activities

import (
	"errors"
	"maps"
	"testing"

	"github.com/Tmwakalasya/preview"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

// An open PR and a successful build of its latest commit: a build that should deploy.
var (
	testPR    = preview.PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	testBuild = preview.Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", Succeeded: true}
)

const testNamespace = "payments-api-42"

func TestNamespaceFor(t *testing.T) {
	for _, tt := range []struct {
		name     string
		repo     string
		prNumber int
		want     string
	}{
		{"lowercase repo", "payments-api", 42, "payments-api-42"},
		{"capital letters are lowered", "Payments-API", 42, "payments-api-42"},
		{"same PR number in another repo", "auth-service", 42, "auth-service-42"},

		// GitHub repo names may also use _ and ., which Kubernetes names can't.
		{"underscore becomes a dash", "payments_api", 42, "payments-api-42"},
		{"dot becomes a dash", "payments.api", 42, "payments-api-42"},
		{"underscores and dots together", "my_service.v2", 7, "my-service-v2-7"},
		{"leading dot is dropped", ".github", 5, "github-5"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := namespaceFor(preview.PullRequest{Repository: tt.repo, PRNumber: tt.prNumber})
			if got != tt.want {
				t.Fatalf("namespaceFor() = %q, want %q", got, tt.want)
			}
			// The same check Kubernetes runs on namespace names.
			if errs := validation.IsDNS1123Label(got); len(errs) > 0 {
				t.Fatalf("%q is not a valid namespace name: %v", got, errs)
			}
		})
	}
}

func TestDeployPreviewCreatesNamespaceAndDeployment(t *testing.T) {
	kube := fake.NewClientset()
	activities := &Activities{Kube: kube}

	if err := activities.DeployPreview(t.Context(), testPR, testBuild); err != nil {
		t.Fatal(err)
	}

	if _, err := kube.CoreV1().Namespaces().Get(t.Context(), testNamespace, metav1.GetOptions{}); err != nil {
		t.Fatalf("namespace %q: %v", testNamespace, err)
	}
	deployment, err := kube.AppsV1().Deployments(testNamespace).Get(t.Context(), "app", metav1.GetOptions{})
	if err != nil {
		t.Fatalf("deployment: %v", err)
	}
	if replicas := deployment.Spec.Replicas; replicas == nil || *replicas != 1 {
		t.Errorf("replicas = %v, want 1", replicas)
	}
	// Kubernetes rejects a Deployment whose selector doesn't match its pod labels.
	selector, podLabels := deployment.Spec.Selector, deployment.Spec.Template.Labels
	if selector == nil || !maps.Equal(selector.MatchLabels, podLabels) {
		t.Errorf("selector %v doesn't match pod labels %v", selector, podLabels)
	}
	containers := deployment.Spec.Template.Spec.Containers
	if len(containers) != 1 || containers[0].Image != "nginx" {
		t.Fatalf("containers = %+v, want one running nginx", containers)
	}
	if ports := containers[0].Ports; len(ports) != 1 || ports[0].ContainerPort != 80 {
		t.Errorf("ports = %+v, want just 80", ports)
	}
}

func TestDeployPreviewIsSafeToRepeat(t *testing.T) {
	kube := fake.NewClientset()
	activities := &Activities{Kube: kube}

	// A new push, or a Temporal retry, runs the activity again.
	for run := 1; run <= 2; run++ {
		if err := activities.DeployPreview(t.Context(), testPR, testBuild); err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
	}

	namespaces, err := kube.CoreV1().Namespaces().List(t.Context(), metav1.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	deployments, err := kube.AppsV1().Deployments(testNamespace).List(t.Context(), metav1.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(namespaces.Items) != 1 || len(deployments.Items) != 1 {
		t.Fatalf("got %d namespaces and %d deployments, want 1 of each", len(namespaces.Items), len(deployments.Items))
	}
}

// If the ShouldDeploy check is removed from DeployPreview, remove this test too.
func TestDeployPreviewRejectsIneligibleBuild(t *testing.T) {
	kube := fake.NewClientset()
	activities := &Activities{Kube: kube}
	failed := testBuild
	failed.Succeeded = false

	if err := activities.DeployPreview(t.Context(), testPR, failed); err == nil {
		t.Fatal("expected an error for a failed build")
	}
	if calls := kube.Actions(); len(calls) != 0 {
		t.Fatalf("expected no calls to Kubernetes, got %v", calls)
	}
}

func TestDeployPreviewStopsWhenNamespaceFails(t *testing.T) {
	kube := fake.NewClientset()
	unreachable := errors.New("cluster unreachable")
	// Apply reaches Kubernetes as a "patch" request. Make the namespace one fail.
	kube.PrependReactor("patch", "namespaces", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, unreachable
	})
	activities := &Activities{Kube: kube}

	if err := activities.DeployPreview(t.Context(), testPR, testBuild); !errors.Is(err, unreachable) {
		t.Fatalf("got error %v, want %v", err, unreachable)
	}
	deployments, err := kube.AppsV1().Deployments(testNamespace).List(t.Context(), metav1.ListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(deployments.Items) != 0 {
		t.Fatal("a Deployment was created even though the namespace failed")
	}
}

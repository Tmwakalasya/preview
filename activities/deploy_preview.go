// Package activities holds Preview's Temporal activities: the steps that talk to
// the outside world. Today that is Kubernetes; GitHub and the database come later.
// Workflow code is not allowed to make network calls, so the workflow asks an
// activity to make them instead.
//
// A preview is a temporary copy of the app, built from a pull request's latest
// commit, with its own link such as https://pr-42.dev.example.com. Reviewers open
// the link to try the change in a browser instead of only reading the code. Each
// new push updates the same preview, and it is removed when the PR closes.
//
// This file holds DeployPreview. It puts a PR's preview into Kubernetes: a
// namespace for the PR, and a Deployment inside it that runs the app.
package activities

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/Tmwakalasya/preview"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	appsv1ac "k8s.io/client-go/applyconfigurations/apps/v1"
	corev1ac "k8s.io/client-go/applyconfigurations/core/v1"
	metav1ac "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var labels = map[string]string{"app": "preview"}

type Activities struct {
	Kube kubernetes.Interface
}

// DeployPreview puts a PR's preview into Kubernetes, or moves it to a new commit.
//
// It does two things, in order:
//  1. Makes sure the PR's namespace exists: its own space in the cluster.
//  2. Runs the app inside that namespace, using a Deployment.
//
// Both steps use Apply, which creates what is missing and updates what changed.
// That makes it safe to run again, on a new push or when Temporal retries it.
//
// It returns nil once Kubernetes accepts the change. That does not mean the app
// is up yet: readiness is checked separately, in the workflow's "wait" step.
func (client *Activities) DeployPreview(ctx context.Context, pr preview.PullRequest, build preview.Build) error {
	if !preview.ShouldDeploy(pr, build) {
		return errors.New("cannot deploy preview: PR is closed or build failed")
	}

	namespace := namespaceFor(pr)

	_, err := client.Kube.CoreV1().Namespaces().Apply(ctx, corev1ac.Namespace(namespace), metav1.ApplyOptions{FieldManager: "preview"})
	if err != nil {
		return err
	}

	// The code below builds this Deployment. It is the same thing, written as YAML:
	//
	//   kind: Deployment
	//   metadata:
	//     name: app                    # fixed name: the namespace is already unique per PR
	//     namespace: <namespace>       # from namespaceFor
	//     labels:
	//       app: preview
	//   spec:
	//     replicas: 1                  # how many copies of the app to run
	//     selector:
	//       matchLabels:
	//         app: preview             # (1) which pods this Deployment manages
	//     template:                    # the pod to run
	//       metadata:
	//         labels:
	//           app: preview           # (2) must match (1), or Kubernetes rejects it
	//       spec:
	//         containers:
	//           - name: app
	//             image: nginx         # first test; later: build.Image
	//             ports:
	//               - containerPort: 80

	deployment := appsv1ac.Deployment("app", namespace).
		WithLabels(labels).
		WithSpec(appsv1ac.DeploymentSpec().
			WithReplicas(1).
			WithSelector(metav1ac.LabelSelector().
				WithMatchLabels(labels)).
			WithTemplate(corev1ac.PodTemplateSpec().
				WithLabels(labels).
				WithSpec(corev1ac.PodSpec().
					WithContainers(corev1ac.Container().
						WithName("app").
						WithImage("nginx"). // first test; later: build.Image
						WithPorts(corev1ac.ContainerPort().
							WithContainerPort(80))))))
	_, err = client.Kube.AppsV1().Deployments(namespace).Apply(ctx, deployment, metav1.ApplyOptions{FieldManager: "preview"})
	if err != nil {
		return err
	}
	return nil
}

// toDashes turns the characters gh allows in repo names but Kubernetes
var toDashes = strings.NewReplacer("_", "-", ".", "-")

// namespaceFor returns the Kubernetes namespace for a PR, like "payments-api-42".
// Kubernetes names may only use lowercase letters, digits and dashes, and must
// dashes, and any dashes left at the start are removed (".github" -> "github").
func namespaceFor(key preview.PullRequest) string {
	repo := strings.ToLower(key.Repository)
	repo = toDashes.Replace(repo)
	repo = strings.TrimLeft(repo, "-")
	return repo + "-" + strconv.Itoa(key.PRNumber)
}

package preview

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// RolloutStatus holds replica counts for one Deployment at a point in time.
type RolloutStatus struct {
	AvailableReplicas  int32
	UpdatedReplicas    int32
	DesiredReplicas    int32
	TotalReplicas      int32
	DesiredGeneration  int64
	ObservedGeneration int64
}

// isRolloutComplete checks replica counts aswell as makes sure the desired generation == observed generation or it would be a false positive
// . A preview must have at least
// one replica, even if scaling to zero was intentional.
func isRolloutComplete(status RolloutStatus) bool {
	return status.DesiredReplicas > 0 &&
		status.UpdatedReplicas == status.DesiredReplicas &&
		status.AvailableReplicas == status.DesiredReplicas &&
		status.TotalReplicas == status.DesiredReplicas && status.DesiredGeneration == status.ObservedGeneration
}

func fetchRolloutStatus(ctx context.Context, client kubernetes.Interface, namespace string, name string) (RolloutStatus, error) {
	deployment, err := client.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return RolloutStatus{}, err
	}

	// Kubernetes defaults an omitted replica count to one. An explicit zero is valid.
	desiredReplicas := int32(1)
	if deployment.Spec.Replicas != nil {
		desiredReplicas = *deployment.Spec.Replicas
	}

	return RolloutStatus{
		AvailableReplicas:  deployment.Status.AvailableReplicas,
		UpdatedReplicas:    deployment.Status.UpdatedReplicas,
		DesiredReplicas:    desiredReplicas,
		TotalReplicas:      deployment.Status.Replicas,
		DesiredGeneration:  deployment.Generation,
		ObservedGeneration: deployment.Status.ObservedGeneration,
	}, nil
}

// newKubernetesClient uses the current kubeconfig context when contextName is empty.
func newKubernetesClient(contextName string) (*kubernetes.Clientset, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	overrides := &clientcmd.ConfigOverrides{CurrentContext: contextName}
	config, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, overrides).ClientConfig()
	if err != nil {
		return nil, err
	}
	return kubernetes.NewForConfig(config)
}

package preview

import "errors"

const (
	actionCreate = "create"
	actionUpdate = "update"
	actionWait   = "wait"
	actionNone   = "none"
)

// reconcile handles one build event against the current in-memory deployments.
// The caller supplies readiness observations and handles PR cleanup separately.
func reconcile(deployments map[PullRequestKey]Deployment, pr PullRequest, build Build) (string, error) {
	if !shouldDeploy(pr, build) {
		return actionNone, nil
	}
	if deployments == nil {
		return "", errors.New("deployment map is not initialized")
	}

	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	current, exists := fetchDeployment(deployments, key)

	// Each new revision starts unready, even if the previous one was ready.
	next := Deployment{Key: key, CommitSHA: build.CommitSHA}
	switch {
	case !exists:
		deployments[key] = next
		return actionCreate, nil
	case current.CommitSHA != next.CommitSHA:
		deployments[key] = next
		return actionUpdate, nil
	case !current.IsReady:
		return actionWait, nil
	default:
		return actionNone, nil
	}
}

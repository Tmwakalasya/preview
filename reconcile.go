package preview

import "errors"

const (
	actionCreate = "create"
	actionUpdate = "update"
	actionDelete = "delete"
	actionWait   = "wait"
	actionNone   = "none"
)

// reconcile uses the latest PR state to manage its in-memory deployment.
// The caller must skip reconciliation if the PR lookup failed.
func reconcile(deployments map[PullRequestKey]Deployment, pr PullRequest, build Build) (string, error) {
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	current, exists := fetchDeployment(deployments, key)

	if !pr.IsOpen {
		if exists {
			delete(deployments, key)
			return actionDelete, nil
		}
		return actionNone, nil
	}

	if !shouldDeploy(pr, build) {
		return actionNone, nil
	}
	if deployments == nil {
		return "", errors.New("deployment map is not initialized")
	}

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

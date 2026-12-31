package preview

const (
	actionCreate = "create"
	actionUpdate = "update"
	actionDelete = "delete"
	actionWait   = "wait"
	actionNone   = "none"
)

// reconcile decides what to do with one PR's preview and returns the deployment
// to keep afterwards. A nil current means no preview exists yet, and a nil result
// means no preview should exist.
// The caller must skip reconciliation if the PR lookup failed.
func reconcile(current *Deployment, pr PullRequest, build Build) (string, *Deployment) {
	if !pr.IsOpen {
		if current != nil {
			return actionDelete, nil
		}
		return actionNone, nil
	}

	if !shouldDeploy(pr, build) {
		return actionNone, current
	}

	// Each new revision starts unready, even if the previous one was ready.
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	next := &Deployment{Key: key, CommitSHA: build.CommitSHA}
	switch {
	case current == nil:
		return actionCreate, next
	case current.CommitSHA != next.CommitSHA:
		return actionUpdate, next
	case !current.IsReady:
		return actionWait, current
	default:
		return actionNone, current
	}
}

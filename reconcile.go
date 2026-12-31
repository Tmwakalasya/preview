package preview

const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
	ActionWait   = "wait"
	ActionNone   = "none"
)

// Reconcile decides what to do with one PR's preview and returns the deployment
// to keep afterwards. A nil current means no preview exists yet, and a nil result
// means no preview should exist.
// The caller must skip reconciliation if the PR lookup failed.
func Reconcile(current *Deployment, pr PullRequest, build Build) (string, *Deployment) {
	if !pr.IsOpen {
		if current != nil {
			return ActionDelete, nil
		}
		return ActionNone, nil
	}

	if !ShouldDeploy(pr, build) {
		return ActionNone, current
	}

	// Each new revision starts unready, even if the previous one was ready.
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	next := &Deployment{Key: key, CommitSHA: build.CommitSHA}
	switch {
	case current == nil:
		return ActionCreate, next
	case current.CommitSHA != next.CommitSHA:
		return ActionUpdate, next
	case !current.IsReady:
		return ActionWait, current
	default:
		return ActionNone, current
	}
}

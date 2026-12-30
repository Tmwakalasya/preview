package preview

import (
	"errors"
	"time"
)

type PullRequest struct {
	Repository string
	CommitSHA  string
	PRNumber   int
	CreatedAt  time.Time
	IsOpen     bool
	Author     string
}

// PullRequestKey stays the same when a new commit is pushed to a PR.
type PullRequestKey struct {
	RepoName string
	PRNumber int
}

type Build struct {
	Repository string
	PRNumber   int
	CommitSHA  string
	Succeeded  bool
}

type Deployment struct {
	Key       PullRequestKey
	CommitSHA string
	IsReady   bool
}

var (
	errInvalidPullRequestKey = errors.New("repository name is required and PR number must be positive")
	errPullRequestNotFound   = errors.New("pull request not found")
)

func fetchPullRequest(prs map[PullRequestKey]PullRequest, repoName string, prNumber int) (PullRequest, error) {
	if repoName == "" || prNumber <= 0 {
		return PullRequest{}, errInvalidPullRequestKey
	}

	key := PullRequestKey{RepoName: repoName, PRNumber: prNumber}
	pr, ok := prs[key]
	if !ok {
		return PullRequest{}, errPullRequestNotFound
	}
	return pr, nil
}

func shouldDeploy(pr PullRequest, build Build) bool {
	return pr.IsOpen &&
		build.Succeeded &&
		pr.Repository != "" &&
		pr.Repository == build.Repository &&
		pr.PRNumber > 0 &&
		pr.PRNumber == build.PRNumber &&
		pr.CommitSHA != "" &&
		pr.CommitSHA == build.CommitSHA
}

// fetchDeployment reports whether a deployment exists, regardless of its readiness.
func fetchDeployment(deployments map[PullRequestKey]Deployment, key PullRequestKey) (Deployment, bool) {
	deployment, ok := deployments[key]
	return deployment, ok
}

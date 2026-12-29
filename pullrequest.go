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

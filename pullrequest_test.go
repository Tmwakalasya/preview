package preview

import (
	"errors"
	"testing"
)

func TestFetchPullRequestValidation(t *testing.T) {
	first := PullRequest{Repository: "payments-api", PRNumber: 1, IsOpen: true}
	open := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	closed := PullRequest{Repository: "auth-service", PRNumber: 42, CommitSHA: "def456", IsOpen: false}
	prs := map[PullRequestKey]PullRequest{
		{RepoName: "payments-api", PRNumber: 1}:  first,
		{RepoName: "payments-api", PRNumber: 42}: open,
		{RepoName: "auth-service", PRNumber: 42}: closed,
	}

	tests := []struct {
		name     string
		repoName string
		prNumber int
		want     PullRequest
		wantErr  error
	}{
		{name: "valid request", repoName: "payments-api", prNumber: 42, want: open},
		{name: "first PR", repoName: "payments-api", prNumber: 1, want: first},
		{name: "closed PR with same number", repoName: "auth-service", prNumber: 42, want: closed},
		{name: "missing PR", repoName: "payments-api", prNumber: 99, wantErr: errPullRequestNotFound},
		{name: "missing repository", repoName: "billing-api", prNumber: 42, wantErr: errPullRequestNotFound},
		{name: "empty repository", repoName: "", prNumber: 42, wantErr: errInvalidPullRequestKey},
		{name: "zero PR number", repoName: "payments-api", prNumber: 0, wantErr: errInvalidPullRequestKey},
		{name: "negative PR number", repoName: "payments-api", prNumber: -1, wantErr: errInvalidPullRequestKey},
		{name: "both inputs invalid", repoName: "", prNumber: -1, wantErr: errInvalidPullRequestKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr, err := fetchPullRequest(prs, tt.repoName, tt.prNumber)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
			if pr != tt.want {
				t.Errorf("got PR %+v, want %+v", pr, tt.want)
			}
		})
	}
}

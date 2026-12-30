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

func TestShouldDeployMatchingBuild(t *testing.T) {
	tests := []struct {
		name     string
		repo     string
		prNumber int
		sha      string
		want     bool
	}{
		{"valid match", "payments-api", 1, "abc123", true},
		{"empty repository", "", 1, "abc123", false},
		{"zero PR number", "payments-api", 0, "abc123", false},
		{"negative PR number", "payments-api", -1, "abc123", false},
		{"empty commit SHA", "payments-api", 1, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pr := PullRequest{Repository: tt.repo, PRNumber: tt.prNumber, CommitSHA: tt.sha, IsOpen: true}
			build := Build{Repository: tt.repo, PRNumber: tt.prNumber, CommitSHA: tt.sha, Succeeded: true}
			if got := shouldDeploy(pr, build); got != tt.want {
				t.Errorf("shouldDeploy() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestShouldDeployRejectsIneligibleBuild(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", Succeeded: true}

	closed := pr
	closed.IsOpen = false
	failed, otherRepo, otherPR, stale := build, build, build, build
	failed.Succeeded = false
	otherRepo.Repository = "auth-service"
	otherPR.PRNumber = 43
	stale.CommitSHA = "def456"

	for _, tt := range []struct {
		name  string
		pr    PullRequest
		build Build
	}{
		{"closed PR", closed, build},
		{"failed build", pr, failed},
		{"different repository", pr, otherRepo},
		{"different PR", pr, otherPR},
		{"outdated commit", pr, stale},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if shouldDeploy(tt.pr, tt.build) {
				t.Error("shouldDeploy() = true, want false")
			}
		})
	}
}

func TestFetchDeployment(t *testing.T) {
	payments := PullRequestKey{RepoName: "payments-api", PRNumber: 42}
	auth := PullRequestKey{RepoName: "auth-service", PRNumber: 42}
	ready := Deployment{Key: payments, CommitSHA: "abc123", IsReady: true}
	starting := Deployment{Key: auth, CommitSHA: "def456", IsReady: false}
	deployments := map[PullRequestKey]Deployment{
		payments: ready,
		auth:     starting,
	}

	tests := []struct {
		name   string
		key    PullRequestKey
		want   Deployment
		wantOK bool
	}{
		{"ready deployment", payments, ready, true},
		{"same PR number in another repo, still starting", auth, starting, true},
		{"missing PR", PullRequestKey{RepoName: "payments-api", PRNumber: 43}, Deployment{}, false},
		{"missing repository", PullRequestKey{RepoName: "billing-api", PRNumber: 42}, Deployment{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fetchDeployment(deployments, tt.key)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("fetchDeployment(%+v) = (%+v, %t), want (%+v, %t)", tt.key, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

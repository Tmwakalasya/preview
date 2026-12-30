package preview

import (
	"maps"
	"testing"
)

func TestReconcileRepeatedBuild(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", Succeeded: true}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	deployments := make(map[PullRequestKey]Deployment)
	want := Deployment{Key: key, CommitSHA: "abc123"}

	check := func(wantAction string) {
		t.Helper()
		action, err := reconcile(deployments, pr, build)
		if err != nil {
			t.Fatal(err)
		}
		if action != wantAction || len(deployments) != 1 || deployments[key] != want {
			t.Fatalf("got %q and %+v, want %q and %+v", action, deployments, wantAction, want)
		}
	}

	check(actionCreate)
	check(actionWait)

	// Simulate the rollout becoming ready between two deliveries.
	want.IsReady = true
	deployments[key] = want
	check(actionNone)

	delete(deployments, key)
	want.IsReady = false
	check(actionCreate)
}

func TestReconcileNewRevision(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", Succeeded: true}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	other := PullRequestKey{RepoName: "auth-service", PRNumber: 42}
	deployments := map[PullRequestKey]Deployment{
		key:   {Key: key, CommitSHA: "abc123", IsReady: true},
		other: {Key: other, CommitSHA: "xyz789", IsReady: true},
	}
	want := maps.Clone(deployments)
	want[key] = Deployment{Key: key, CommitSHA: "def456", IsReady: false}

	action, err := reconcile(deployments, pr, build)
	if err != nil {
		t.Fatal(err)
	}
	if action != actionUpdate || !maps.Equal(deployments, want) {
		t.Fatalf("got %q and %+v, want update and %+v", action, deployments, want)
	}
}

func TestReconcileClosedPR(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", IsOpen: false}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	other := PullRequestKey{RepoName: "auth-service", PRNumber: 42}
	want := map[PullRequestKey]Deployment{
		other: {Key: other, CommitSHA: "xyz789", IsReady: true},
	}
	build := Build{Repository: pr.Repository, PRNumber: pr.PRNumber, CommitSHA: pr.CommitSHA, Succeeded: true}

	for _, tt := range []struct {
		name  string
		ready bool
		build Build
	}{
		{"ready with successful build", true, build},
		{"starting without a build result", false, Build{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			deployments := maps.Clone(want)
			deployments[key] = Deployment{Key: key, CommitSHA: pr.CommitSHA, IsReady: tt.ready}

			// Deliver the same closure twice. Only the first call removes a preview.
			for _, wantAction := range []string{actionDelete, actionNone} {
				action, err := reconcile(deployments, pr, tt.build)
				if err != nil {
					t.Fatal(err)
				}
				if action != wantAction || !maps.Equal(deployments, want) {
					t.Fatalf("got %q and %+v, want %q and %+v", action, deployments, wantAction, want)
				}
			}
		})
	}
}

func TestReconcileIgnoresIneligibleBuilds(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", Succeeded: true}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	stale, failed := build, build
	stale.CommitSHA = "abc123"
	failed.Succeeded = false

	for _, tt := range []struct {
		name  string
		build Build
	}{
		{"late build for an older commit", stale},
		{"failed build", failed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			deployments := make(map[PullRequestKey]Deployment)
			for _, existing := range []bool{false, true} {
				if existing {
					deployments[key] = Deployment{Key: key, CommitSHA: "def456", IsReady: true}
				}
				before := maps.Clone(deployments)
				action, err := reconcile(deployments, pr, tt.build)
				if err != nil {
					t.Fatal(err)
				}
				if action != actionNone || !maps.Equal(deployments, before) {
					t.Fatalf("got %q and %+v, want no change to %+v", action, deployments, before)
				}
			}
		})
	}
}

func TestReconcileUninitializedMap(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", Succeeded: true}
	if _, err := reconcile(nil, pr, build); err == nil {
		t.Fatal("expected an error before writing to an uninitialized deployment map")
	}
}

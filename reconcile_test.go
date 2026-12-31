package preview

import "testing"

// sameDeployment reports whether two deployments match, treating two nils as equal.
func sameDeployment(a, b *Deployment) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func TestReconcileRepeatedBuild(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "abc123", Succeeded: true}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	want := Deployment{Key: key, CommitSHA: "abc123"}

	// current plays the workflow's role: it keeps whatever Reconcile returns.
	var current *Deployment
	check := func(wantAction string) {
		t.Helper()
		action, next := Reconcile(current, pr, build)
		if action != wantAction || !sameDeployment(next, &want) {
			t.Fatalf("got %q and %+v, want %q and %+v", action, next, wantAction, want)
		}
		current = next
	}

	check(ActionCreate)
	check(ActionWait)

	// Simulate the rollout becoming ready between two deliveries.
	current.IsReady = true
	want.IsReady = true
	check(ActionNone)

	// Simulate the deployment disappearing while the PR is open.
	current = nil
	want.IsReady = false
	check(ActionCreate)
}

func TestReconcileNewRevision(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", IsOpen: true}
	build := Build{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", Succeeded: true}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
	current := &Deployment{Key: key, CommitSHA: "abc123", IsReady: true}
	before := *current
	want := Deployment{Key: key, CommitSHA: "def456", IsReady: false}

	action, next := Reconcile(current, pr, build)
	if action != ActionUpdate || !sameDeployment(next, &want) {
		t.Fatalf("got %q and %+v, want update and %+v", action, next, want)
	}
	if *current != before {
		t.Fatalf("Reconcile changed its input to %+v, want it left as %+v", *current, before)
	}
}

func TestReconcileClosedPR(t *testing.T) {
	pr := PullRequest{Repository: "payments-api", PRNumber: 42, CommitSHA: "def456", IsOpen: false}
	key := PullRequestKey{RepoName: pr.Repository, PRNumber: pr.PRNumber}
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
			current := &Deployment{Key: key, CommitSHA: pr.CommitSHA, IsReady: tt.ready}

			// Deliver the same closure twice. Only the first call removes a preview.
			for _, wantAction := range []string{ActionDelete, ActionNone} {
				action, next := Reconcile(current, pr, tt.build)
				if action != wantAction || next != nil {
					t.Fatalf("got %q and %+v, want %q and no deployment", action, next, wantAction)
				}
				current = next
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
			// With and without a running preview, nothing should change.
			for _, current := range []*Deployment{nil, {Key: key, CommitSHA: "def456", IsReady: true}} {
				action, next := Reconcile(current, pr, tt.build)
				if action != ActionNone || next != current {
					t.Fatalf("got %q and %+v, want none and the unchanged %+v", action, next, current)
				}
			}
		})
	}
}

// Package workflows holds Preview's Temporal workflows.
//
// PreviewWorkflow runs once per pull request. It listens for PR and build
// signals from the webhook server, asks Reconcile what to do, and runs
// activities to carry it out.
package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"github.com/Tmwakalasya/preview"
	"github.com/Tmwakalasya/preview/activities"
)

// Signal names the webhook server sends to a PR's workflow. SignalPullRequest
// carries a preview.PullRequest, and SignalBuild carries a preview.Build.
const (
	SignalPullRequest = "pull-request"
	SignalBuild       = "build"
)

// WorkflowInput says which pull request a workflow is for.
type WorkflowInput struct {
	Key preview.PullRequestKey
}

// PreviewWorkflow keeps one pull request's preview in step with the PR. It waits
// for the latest PR and build, asks Reconcile what to do, and deploys the preview
// on create or update.
func PreviewWorkflow(ctx workflow.Context, input WorkflowInput) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	})

	var (
		current *preview.Deployment
		pr      preview.PullRequest
		build   preview.Build
	)

	waitForSignals(ctx, &pr, &build)
	action, next := preview.Reconcile(current, pr, build)

	switch action {
	case preview.ActionCreate, preview.ActionUpdate:
		if err := runDeployPreviewActivity(ctx, pr, build); err != nil {
			return err
		}
		current = next

		// TODO:
		//  - after deploying: runRecordDeploymentActivity to save it in the DB
		//  - case ActionDelete: runDeletePreviewActivity, then return (the workflow ends)
		//  - case ActionWait: runCheckReadyActivity; if ready, set current.IsReady = true
		//  - case ActionNone: do nothing; wait for the next signal
		//  - wrap everything after the activity options in a for loop
	}

	return nil
}

// waitForSignals waits until a PR or build signal arrives, then takes any others
// that already arrived, so pr and build hold the newest of each.
func waitForSignals(ctx workflow.Context, pr *preview.PullRequest, build *preview.Build) {
	prSignals := workflow.GetSignalChannel(ctx, SignalPullRequest)
	buildSignals := workflow.GetSignalChannel(ctx, SignalBuild)

	selector := workflow.NewSelector(ctx)
	selector.AddReceive(prSignals, func(c workflow.ReceiveChannel, _ bool) { c.Receive(ctx, pr) })
	selector.AddReceive(buildSignals, func(c workflow.ReceiveChannel, _ bool) { c.Receive(ctx, build) })
	selector.Select(ctx)

	for prSignals.ReceiveAsync(pr) {
	}
	for buildSignals.ReceiveAsync(build) {
	}
}

// runDeployPreviewActivity runs the DeployPreview activity and waits until
// Kubernetes accepts the change. The nil *Activities only names the activity;
// the worker holds the real one.
func runDeployPreviewActivity(ctx workflow.Context, pr preview.PullRequest, build preview.Build) error {
	var a *activities.Activities
	return workflow.ExecuteActivity(ctx, a.DeployPreview, pr, build).Get(ctx, nil)
}

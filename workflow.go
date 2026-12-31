package preview

import (
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

type WorkflowInput struct {
	Key   PullRequestKey
}


func previewWorkflow(ctx workflow.Context, input WorkflowInput) error {
	// will write this later, but what this workflow will do is:
	// 1. get the repoName and prNumber info from the input key, and the PR and build info from signals
	// 2. call reconcile to determine what action to take
	// 3. if action is create or update, run an activity to deploy the preview
	// 4. if action is delete, run an activity to delete the preview, then end the workflow
	// 5. if action is wait, wait for the current deployment to become ready, then mark it ready
	// 6. if action is none, do nothing until the next signal
	// 7. go back to step 2
}
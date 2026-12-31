<p align="center">
  <img src="docs/brand/preview.png" width="112" height="112" alt="">
</p>
<h1 align="center">Preview</h1>
<p align="center">Self-hosted pull request environments for Kubernetes</p>

Preview is a Go project for teams that want to review changes without competing for a shared staging environment. The goal is to give each pull request a stable URL like `https://pr-42.dev.example.com`. Reviewers keep the same link as commits change.

**Current status** · The Go reconciler creates, updates and removes previews in memory. GitHub integration, Kubernetes deployments and HTTPS routing are planned.

[Explore the controller](https://tmwakalasya.github.io/preview/) to see how PR status, build results and deployment readiness affect the next action.

## Run the tests

Use Go 1.26 or later from the repository root. The tests run locally without a cluster or cloud credentials.

```sh
go test ./...
go test -v -run '^TestReconcile' ./...
```

## How reconciliation works

The repository and PR number identify a preview. The commit SHA identifies the revision it should serve. A new commit changes the revision while keeping the same preview.

[`shouldDeploy`](pullrequest.go#L54) accepts a successful build only when its repository, PR number and commit SHA match the current open PR. This prevents a delayed build for commit A from rolling back a preview after the PR has moved to B.

[`reconcile`](reconcile.go#L15) checks the PR state first. When a PR closes, it removes that PR's deployment and returns `delete`, even if the rollout is still starting. Repeating the closure returns `none`. If the PR lookup fails, the caller must skip reconciliation and preserve the preview.

For an open PR with an eligible build, the reconciler makes one decision per call.

| Observed state | Action | Effect on the in-memory store |
| --- | --- | --- |
| No deployment exists | `create` | Add the requested revision with readiness set to false. |
| The stored revision differs | `update` | Replace the revision and reset readiness. |
| The revision matches and is still starting | `wait` | Leave the entry unchanged. |
| The revision matches and is ready | `none` | Leave the entry unchanged. |

The caller supplies readiness and decides when to check again. Replaying a build while its revision is starting returns `wait` without restarting the rollout.

## Planned architecture

The initial Google Kubernetes Engine (GKE) deployment will support one stateless application from a trusted repository. Each pull request will have its own namespace, Deployment, Service and HTTPRoute. A shared HTTPS Gateway will route requests by hostname so reviewers can keep the same URL across revisions.

GitHub Actions will publish each image to Artifact Registry. The controller will deploy the image by digest only if the build still matches the latest commit on the open pull request.

![GitHub Actions publishes an image, the Go controller reconciles the PR namespace, and the shared Gateway routes reviewers to ready pods.](docs/diagrams/architecture.png)

### Rollout verification

During a rollout, the preview URL can return `200 OK` while still serving the previous revision. The controller will report success on GitHub only after it verifies that the URL serves the requested commit.

<details>
<summary>Rollout timeline for PR #42</summary>

![Timeline showing the preview serving A at 3:03 PM and B at 3:04 PM, when the controller reports success.](docs/diagrams/sequence.png)

</details>

### Cleanup and recovery

When GitHub confirms that a pull request has closed or merged, the controller will delete the preview namespace it owns and verify removal. After a restart, it will check each managed namespace against its pull request to catch closures it missed while offline.

| Scenario | Expected behavior |
| --- | --- |
| A rollout times out | Mark the deployment as failed for that commit. |
| A Deployment disappears while its PR is open | Recreate it from the successful build for the current commit. |
| GitHub times out when the controller checks a PR | Keep the namespace until GitHub confirms the PR is closed. |

<details>
<summary>Controller states and recovery paths</summary>

![Transitions from waiting to deployment, readiness, failure, retry, and deletion.](docs/diagrams/lifecycle.png)

</details>

## Roadmap

- [x] Validate build eligibility and reconcile in-memory deployments.
- [x] Remove in-memory previews for closed PRs.
- [ ] Preserve previews when a live PR lookup fails.
- [ ] Read live PR and build state from GitHub.
- [ ] Reconcile Kubernetes workloads and verify the revision served over HTTPS.
- [ ] Provision shared GKE infrastructure with Terraform.

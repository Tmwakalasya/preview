<p align="center">
  <img src="docs/brand/preview.png" width="112" height="112" alt="">
</p>
<h1 align="center">Preview</h1>
<p align="center">Self-hosted pull request environments for Kubernetes</p>

Preview is a Go project for teams that want to review changes without competing for a shared staging environment. The goal is to give each pull request a stable URL like `https://pr-42.dev.example.com`. Reviewers keep the same link as commits change.

**Current status** · The Go reconciler creates, updates and removes previews in memory. GitHub integration, Kubernetes deployments and HTTPS routing are planned.

## Run the tests

Use Go 1.25 or later from the repository root. The tests run locally without a cluster or cloud credentials.

```sh
go test ./...
go test -v -run '^TestReconcile' ./...
```

Start with [`TestReconcileRepeatedBuild`](reconcile_test.go#L8). It delivers the same successful build for PR #42 several times, marks the deployment ready, then removes it to simulate a missing preview.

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

The first deployment target is one stateless application in a trusted repository on Google Kubernetes Engine (GKE). Each preview will have its own namespace, Deployment, Service and HTTPRoute. All previews will share a cluster and an HTTPS Gateway.

![GitHub Actions publishes an image, the Go controller reconciles the PR namespace, and the shared Gateway routes reviewers to ready pods.](docs/diagrams/architecture.png)

In this example, PR #42 points to commit B (purple) while the preview still serves A (green). [Edit the architecture diagram in Excalidraw](docs/diagrams/architecture.excalidraw)

### Deployment lifecycle

1. **Build.** GitHub Actions publishes the image to Artifact Registry and records its digest against the commit.
2. **Reconcile.** The controller checks the current PR and deploys the eligible image by digest.
3. **Verify.** The controller checks that the preview URL serves the expected revision before reporting success on GitHub.
4. **Clean up.** After GitHub confirms closure or merge, the controller deletes the namespace it owns and verifies removal.

<details>
<summary>Deployment sequence for PR #42</summary>

The preview returns `200 OK` at both 3:03 PM and 3:04 PM. Only the second response identifies commit B, so the controller waits until then to report success.

![Timeline showing the preview serving A at 3:03 PM and B at 3:04 PM, when the controller reports success.](docs/diagrams/sequence.png)

[Deployment sequence source](docs/diagrams/sequence.excalidraw)

</details>

### Recovery scenarios

The controller will compare open pull requests with the namespaces it owns after a restart. Checking both sets lets it find previews whose pull requests closed while it was offline.

| Scenario | Expected behavior |
| --- | --- |
| A rollout times out | Mark the deployment as failed for that commit. |
| A Deployment disappears while its PR is open | Recreate it from the successful build for the current commit. |
| GitHub times out when the controller checks a PR | Keep the namespace until GitHub confirms the PR is closed. |
| A PR closes while the controller is offline | On restart, confirm closure and remove any remaining preview resources. |

<details>
<summary>Controller states and recovery paths</summary>

![Transitions from waiting to deployment, readiness, failure, retry, and deletion.](docs/diagrams/lifecycle.png)

[Controller state diagram source](docs/diagrams/lifecycle.excalidraw)

</details>

## Roadmap

- [x] Validate build eligibility and reconcile in-memory deployments.
- [x] Remove in-memory previews for closed PRs.
- [ ] Preserve previews when a live PR lookup fails.
- [ ] Read live PR and build state from GitHub.
- [ ] Reconcile Kubernetes workloads and verify the revision served over HTTPS.
- [ ] Provision shared GKE infrastructure with Terraform.

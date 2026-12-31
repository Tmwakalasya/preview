<p align="center">
  <img src="docs/brand/pip.svg" width="112" height="112" alt="Pip, the Preview mascot">
</p>
<h1 align="center">Preview</h1>
<p align="center">Self-hosted pull request environments for Kubernetes</p>

Preview is a Go controller in development for teams that share a staging environment. The goal is to give each pull request its own URL, such as `https://pr-42.dev.example.com`. Reviewers keep the same link across commits, and closing the pull request removes its environment.

**Project status** · The Go package reconciles previews in memory and evaluates Kubernetes rollout counts in a separate function. The tests run locally. GitHub events, the Kubernetes API and HTTPS routing are planned integrations.

[Explore the interactive controller guide](https://tmwakalasya.github.io/preview/) · [Reconciliation tests](reconcile_test.go) · [Rollout tests](kubernetes_test.go)

## Planned GKE architecture

The first deployment will support one stateless application from a trusted repository on Google Kubernetes Engine (GKE). Terraform will provision the shared infrastructure. The controller will manage each PR's resources inside the cluster.

![GitHub Actions publishes an image, the Go controller reconciles the PR namespace, and the shared Gateway routes reviewers to ready pods.](docs/diagrams/architecture.png)

1. **Build.** GitHub Actions publishes an image to Artifact Registry and records its digest against the commit.
2. **Deploy.** The controller checks the current PR head and deploys the matching image by digest into a namespace dedicated to the PR.
3. **Route.** A shared HTTPS Gateway uses each preview's HTTPRoute to send requests to its Service. The hostname stays stable as pods change.
4. **Verify.** The controller checks the rollout and verifies the revision served at the preview URL. An HTTP `200` alone can come from an old pod.
5. **Clean up.** After GitHub confirms closure or merge, the controller deletes the namespace it owns and verifies removal.

<details>
<summary>Deployment timeline for PR #42</summary>

![Timeline showing the preview serving A at 3:03 PM and B at 3:04 PM, when the controller reports success.](docs/diagrams/sequence.png)

</details>

## Run the tests

Use Go 1.26 or later from the repository root. The tests run locally without a cluster or cloud credentials.

```sh
go test ./...
```

To inspect individual reconciliation decisions and rollout scenarios, run the focused tests in verbose mode.

```sh
go test -v -run '^TestReconcile' ./...
go test -v -run '^TestIsRolloutComplete$' ./...
```

## How Preview chooses a revision

[`Reconcile`](reconcile.go#L15) checks the PR state first. When a PR closes, it removes that PR's deployment and returns `delete`, even if the rollout is still starting. Repeating the closure returns `none`. If the PR lookup fails, the caller must skip reconciliation and preserve the preview.


[`shouldDeploy`](pullrequest.go#L54) requires an open PR, a successful build, and matching repository, PR number and nonempty commit SHA. [`reconcile`](reconcile.go#L15) compares those inputs with the stored deployment and returns one action per call.

| PR and build state | Stored preview | Action |
| --- | --- | --- |
| Closed PR | Present, including a rollout in progress | `delete` |
| Closed PR | Already absent | `none` |
| Open PR, failed or mismatched build | Any | `none` |
| Open PR, eligible build | Absent | `create` |
| Open PR, eligible build | Different commit | `update` |
| Open PR, eligible build | Same commit, still starting | `wait` |
| Open PR, eligible build | Same commit, ready | `none` |

Creating or updating a preview resets its readiness. Repeating a build while its rollout is in progress leaves the rollout alone. The caller supplies readiness and must skip reconciliation if the PR lookup fails.

## Why five available replicas can be misleading

During a local Nginx rollout on OrbStack, the Deployment targeted five replicas with `maxSurge: 1` and `maxUnavailable: 0`. At one point, four new pods and one old pod were ready. The fifth new pod was still starting. A reviewer could still reach the previous revision.

The [rollout tests](kubernetes_test.go) model that overlap and the final state.

| Snapshot | Desired | Updated | Available | Total | Count check |
| --- | ---: | ---: | ---: | ---: | --- |
| One old pod still serving | 5 | 5 | 5 | 6 | Incomplete |
| All replacements available | 5 | 5 | 5 | 5 | Complete |
| Scaled to zero | 0 | 0 | 0 | 0 | Incomplete |

[`isRolloutComplete`](kubernetes.go) requires a positive desired count and exact matches for updated, available and total replicas. The total catches the extra pod in the first row. A preview with zero replicas cannot serve a reviewer.

This check operates on a supplied snapshot. It cannot establish whether Kubernetes has observed the latest Deployment generation or which commit the URL serves. The planned controller will verify both before reporting success to GitHub.

## Planned recovery behavior

| Scenario | Planned response |
| --- | --- |
| GitHub times out during a PR lookup | Preserve the preview and check again before taking action. |
| A rollout times out | Report failure for the affected commit. |
| A Deployment disappears while the PR is open | Recreate it from the successful build for the current commit. |
| A PR closes while the controller is offline | On restart, compare managed namespaces with GitHub state and clean up confirmed closures. |

<details>
<summary>Controller states and recovery paths</summary>

![Transitions from waiting to deployment, readiness, failure, retry, and deletion.](docs/diagrams/lifecycle.png)

</details>

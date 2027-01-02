<p align="center">
  <img src="docs/brand/pip.svg" width="112" height="112" alt="Pip, the Preview mascot">
</p>
<h1 align="center">Preview</h1>
<p align="center">Self-hosted pull request environments for Kubernetes</p>

Preview is a Go controller in development for teams that share a staging environment. The goal is to give each pull request its own URL, such as `https://pr-42.dev.example.com`. Reviewers keep the same link across commits, and closing the pull request removes its environment.

**Project status** · Preview reconciles PRs and builds in memory. Separately, it can use a selected kubeconfig context to read a Kubernetes Deployment and check its rollout. Connecting those checks to reconciliation, handling GitHub events and routing HTTPS traffic are still planned.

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

Use Go 1.27 or later. Preview reads Deployments through `client-go`. The tests use a fake Kubernetes client and a temporary kubeconfig, so you can run them without a cluster or cloud credentials.

```sh
go test ./...
```

To inspect individual reconciliation decisions and rollout scenarios, run the focused tests in verbose mode.

```sh
go test -v -run '^TestReconcile' ./...
go test -v -run '^Test(IsRolloutComplete|FetchRolloutStatus|NewKubernetesClient)' ./...
```

## How Preview chooses a revision

The repository and PR number identify the environment. The commit SHA identifies the revision. If a PR moves from commit A to B while a build for A is still running, a late success for A must leave the preview unchanged.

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

The [rollout tests](kubernetes_test.go) cover that overlap and a second way the counts can mislead you. After an image change, the Deployment can still report five healthy replicas from the previous generation.

| Snapshot | Desired | Updated | Available | Total | Generation | Observed | Rollout |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Status still reflects generation 4 | 5 | 5 | 5 | 5 | 5 | 4 | Incomplete |
| One old pod still serving | 5 | 5 | 5 | 6 | 5 | 5 | Incomplete |
| All replacements available | 5 | 5 | 5 | 5 | 5 | 5 | Complete |
| Scaled to zero | 0 | 0 | 0 | 0 | 6 | 6 | Incomplete |

[`fetchRolloutStatus`](kubernetes.go) reads the replica counts and both generations from one Deployment. [`isRolloutComplete`](kubernetes.go) requires the controller's `status.observedGeneration` to match `metadata.generation`. The desired count must be positive, and updated, available and total replicas must each equal that count.

This tells us whether the rollout was complete when we read the Deployment. We still plan to verify which commit the preview URL serves before reporting success to GitHub.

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

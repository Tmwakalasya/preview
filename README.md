# Preview

Preview is a proposed Go controller that gives each GitHub pull request its own HTTPS endpoint on Google Kubernetes Engine (GKE). Reviewers can test changes side by side without overwriting a shared staging deployment.

For example, PR #42 gets `https://pr-42.dev.example.com`. The URL stays the same across commits. Closing or merging the pull request removes its environment.

> **Design stage.** This repository documents the architecture and controller behavior. The Go controller and Terraform configuration are planned.

## Architecture

The initial design targets one trusted repository and one stateless application. Each pull request gets a Kubernetes namespace with its own Deployment, Service, and HTTPRoute. All previews share a cluster and an HTTPS Gateway.

![GitHub Actions publishes an image, the Go controller reconciles the PR namespace, and the shared Gateway routes reviewers to ready pods.](docs/diagrams/architecture.png)

| Component | Responsibility |
| --- | --- |
| GitHub | Records the pull request state, current commit, and deployment status. |
| GitHub Actions | Builds the commit, pushes the image to Artifact Registry, and records its digest. |
| Go controller | Compares the pull request with the running environment, applies changes, and reports readiness. |
| GKE | Runs the application and routes each preview hostname to its Service. |
| Terraform | Provisions the infrastructure shared across previews. |

## Deployment lifecycle

The pull request identifies the environment. The commit identifies the revision that should be running.

1. **Build.** GitHub Actions publishes an image and associates its digest with the commit.
2. **Reconcile.** The controller checks that the pull request is still open and the build matches its current commit. It creates or updates the workload using the image digest.
3. **Verify.** The controller waits for the rollout and checks that the preview URL serves the expected revision before reporting success on GitHub.
4. **Clean up.** Once GitHub confirms closure or merge, the controller deletes the namespace it owns and verifies that it is gone.

<details>
<summary>Deployment sequence for PR #42</summary>

![Sequence from building commit B through verifying the deployed revision and posting the preview URL on GitHub.](docs/diagrams/sequence.png)

</details>

## Failure recovery

The controller reconstructs state from GitHub and Kubernetes after a restart. It checks both open pull requests and namespaces it owns so it can recover even if it missed a closure event.

| Scenario | Expected behavior |
| --- | --- |
| The build for commit A finishes after the build for B | Ignore A if B is still the current commit. |
| A rollout times out | Mark the deployment as failed for that commit. |
| A Deployment disappears while its PR is open | Recreate it from the successful build for the current commit. |
| GitHub times out when the controller checks a PR | Keep the namespace until GitHub confirms the PR is closed. |
| A PR closes while the controller is offline | On restart, confirm closure and remove any remaining preview resources. |

<details>
<summary>Controller states and recovery paths</summary>

![Transitions from waiting to deployment, readiness, failure, retry, and deletion.](docs/diagrams/lifecycle.png)

</details>

## Editable diagrams

[Architecture](docs/diagrams/architecture.excalidraw) · [Deployment sequence](docs/diagrams/sequence.excalidraw) · [Controller states](docs/diagrams/lifecycle.excalidraw)

Open a source file in [Excalidraw](https://excalidraw.com/). After editing, save the source and export a 2× PNG with a light background and the same base name in `docs/diagrams/`.

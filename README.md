# Preview

Preview is a proposed Go controller for pull request environments on Google Kubernetes Engine (GKE). Each GitHub pull request gets a dedicated HTTPS endpoint so reviewers can test changes side by side.

For example, PR #42 keeps the same URL, `https://pr-42.dev.example.com`, across commits. When the PR closes or merges, the controller removes its environment.

> **Status** · Design phase. The diagrams and workflows describe the planned behavior.

## Architecture

The initial design supports one stateless application in a trusted repository. Each preview has its own Kubernetes namespace, Deployment, Service, and HTTPRoute. All previews share a cluster and an HTTPS Gateway.

![GitHub Actions publishes an image, the Go controller reconciles the PR namespace, and the shared Gateway routes reviewers to ready pods.](docs/diagrams/architecture.png)

PR #42 points to commit B (purple) while GKE still serves A (green). The controller checks that B passed its build before updating the deployment. [Architecture source](docs/diagrams/architecture.excalidraw)

| Component | Responsibility |
| --- | --- |
| GitHub | Records the pull request state, current commit, and deployment status. |
| GitHub Actions | Builds the commit, pushes the image to Artifact Registry, and records its digest. |
| Go controller | Compares the pull request with the running environment, applies changes, and reports readiness. |
| GKE | Runs the application and routes each preview hostname to its Service. |
| Terraform | Provisions the infrastructure shared across previews. |

## Deployment lifecycle

1. **Build.** GitHub Actions publishes an image and associates its digest with the commit.
2. **Reconcile.** The controller checks that the pull request is still open and the build matches its current commit. It creates or updates the workload using the image digest.
3. **Verify.** The controller waits for the rollout and checks that the preview URL serves the expected revision before reporting success on GitHub.
4. **Clean up.** Once GitHub confirms closure or merge, the controller deletes the namespace it owns and verifies that it is gone.

<details>
<summary>Deployment sequence for PR #42</summary>

The preview returns `200 OK` at both 3:03 PM and 3:04 PM. Only the second response identifies commit B, so the controller waits until then to report success.

![Timeline showing the preview serving A at 3:03 PM and B at 3:04 PM, when the controller reports success.](docs/diagrams/sequence.png)

[Deployment sequence source](docs/diagrams/sequence.excalidraw)

</details>

## Failure recovery

After a restart, the controller checks both open pull requests and the namespaces it owns. This lets it find previews whose pull requests closed while it was offline.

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

[Controller state diagram source](docs/diagrams/lifecycle.excalidraw)

</details>

# Preview

A design for a Go controller that gives each pull request a temporary HTTPS endpoint on Google Kubernetes Engine (GKE).

Open PR #42 and a reviewer gets `https://pr-42.dev.example.com`. Push commit B and the URL stays the same. Close the PR and the controller removes its namespace. The example assumes one trusted repository, one stateless application and one shared cluster.

**Status** · Design only. You can explore the controller’s behavior without a cloud account.

## 1. Who owns what?

GitHub records the PR’s current commit. GitHub Actions builds that commit and records the image digest. Kubernetes reports what is running. The Go controller compares these observations and decides what must change.

![Architecture showing the build path, Go controller, shared Gateway and PR namespace](docs/diagrams/architecture.png)

[Editable architecture](docs/diagrams/architecture.excalidraw)

## 2. When is a preview ready?

Suppose the build for A finishes after the build for B. The controller checks the current PR head before applying a build. If GitHub still reports B, the late result for A is irrelevant. A successful image build alone cannot prove that the reviewer’s URL serves B.

![Sequence from the build of B to a revision check through the preview URL](docs/diagrams/sequence.png)

[Editable deployment sequence](docs/diagrams/sequence.excalidraw)

## 3. What if the controller crashes?

The controller can recover by reading GitHub and Kubernetes again. It needs to inspect the namespaces it owns as well as open PRs. Otherwise, a PR closed during an outage would disappear from the open list and leave its namespace behind.

![Controller states for a new build, a failed rollout, a missing deployment and a closed PR](docs/diagrams/lifecycle.png)

[Editable controller states](docs/diagrams/lifecycle.excalidraw)

## First session

Read §4.4, *Structs*, in *The Go Programming Language*. Then work through this case on paper.

1. The controller creates namespace `pr-42` and crashes before creating the Service.
2. The developer closes PR #42 while the controller is offline.
3. The controller restarts. Kubernetes returns the namespace, but GitHub times out.

**What does the controller know for sure?** Sketch the information it needs to decide whether to create, wait or delete. Repeat the exercise with a confirmed closure, then with a second restart after cleanup.

## Editing the drawings

Open [Excalidraw](https://excalidraw.com/) and drag in a local `.excalidraw` file from [docs/diagrams](docs/diagrams/). Save your changes back to that file. Export a matching light-background PNG at 2× under the same base name to update the illustrations above.

# hello_api

A small Go API, deployed to Kubernetes with GitHub Actions, Helm and Argo CD.

    git push -> GitHub Actions: test, build, push image to ghcr.io
             -> Actions commits the new image tag to chart/hello-api/values.yaml
             -> Argo CD (in the cluster) sees the commit and syncs the chart

Argo CD pulls from GitHub, so GitHub never needs access to the cluster.
Helm needs no install on the cluster: Argo CD renders the chart itself.

| Path | Purpose |
|---|---|
| `main.go`, `main_test.go` | API: `/` and `/healthz` on port 8080 |
| `Dockerfile` | Container image |
| `chart/hello-api/` | Helm chart (2 replicas, NodePort 30080) |
| `.github/workflows/ci.yaml` | CI pipeline |
| `argocd/application.yaml` | Tells Argo CD what to deploy |

## Setup

### 1. Push to GitHub

    git push -u origin main

The username `kunwarsgujral` is set in `chart/hello-api/values.yaml` and
`argocd/application.yaml`. If you fork this repo, change it in both.

### 2. Make the image public

When the `ci` workflow is green, open your GitHub profile > Packages >
`hello_api` > Package settings, and set visibility to public if it is private.
Otherwise the cluster cannot pull it without an image pull secret.

### 3. Install Argo CD (where kubectl reaches the cluster)

    kubectl create namespace argocd
    kubectl apply --server-side -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.7/manifests/install.yaml
    kubectl -n argocd rollout status deploy/argocd-server --timeout=5m

### 4. Deploy the app

    kubectl apply -f argocd/application.yaml
    kubectl -n argocd get application hello-api
    curl http://<node-ip>:30080/

### Argo CD UI

    kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d; echo
    kubectl -n argocd port-forward svc/argocd-server 8443:443

Open https://localhost:8443 and log in as `admin`.

## Everyday use

Push a change to `main`. Argo CD polls every few minutes, so the rollout
follows shortly after CI finishes. Run `git pull` before your next push,
because CI commits the image tag to `main`. To roll back, `git revert` the
`deploy:` commit.

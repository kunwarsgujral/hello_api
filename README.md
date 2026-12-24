# hello_api

A small Go API, deployed to Kubernetes with GitHub Actions, Helm and Argo CD.

    git push -> GitHub Actions: test, build, push image to ghcr.io
             -> Actions commits the new image tag to values-dev.yaml
             -> Argo CD (in the cluster) sees the commit and syncs dev
    promote  -> copies the tested tag from dev to stage, then stage to prod

Argo CD pulls from GitHub, so GitHub never needs access to the cluster.
Helm needs no install on the cluster: Argo CD renders the chart itself.

| Path | Purpose |
|---|---|
| `main.go`, `main_test.go` | API: `/` and `/healthz` on port 8080 |
| `Dockerfile` | Container image |
| `chart/hello-api/` | Helm chart, shared defaults and one `values-<env>.yaml` per environment |
| `.github/workflows/ci.yaml` | Test, build, deploy to dev |
| `.github/workflows/promote.yaml` | Promote to stage or prod |
| `argocd/root.yaml` | App of apps, the only file applied by hand |
| `argocd/apps/` | One Argo CD Application per environment |

## Environments

| Env | Namespace | Port | Replicas | Updated by |
|---|---|---|---|---|
| dev | `hello-api-dev` | 30081 | 1 | every push to `main` |
| stage | `hello-api-stage` | 30082 | 1 | `promote` workflow, target `stage` |
| prod | `hello-api-prod` | 30080 | 2 | `promote` workflow, target `prod` |

## Setup

### 1. Push to GitHub

    git push -u origin main

The username `kunwarsgujral` is set in `chart/hello-api/values.yaml` and
the files in `argocd/`. If you fork this repo, change it in all of them.

### 2. Make the image public

When the `ci` workflow is green, open your GitHub profile > Packages >
`hello_api` > Package settings, and set visibility to public if it is private.
Otherwise the cluster cannot pull it without an image pull secret.

### 3. Install Argo CD (where kubectl reaches the cluster)

    kubectl create namespace argocd
    kubectl apply --server-side -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.7/manifests/install.yaml
    kubectl -n argocd rollout status deploy/argocd-server --timeout=5m

### 4. Deploy the app

    kubectl apply -f argocd/root.yaml
    kubectl -n argocd get applications
    curl http://<node-ip>:30080/

### Argo CD UI

    kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d; echo
    kubectl -n argocd port-forward svc/argocd-server 8443:443

Open https://localhost:8443 and log in as `admin`.

## Everyday use

Push a change to `main` and it reaches dev a few minutes after CI finishes.
To promote it, open GitHub > Actions > promote > Run workflow, and pick `stage`,
then `prod` once stage looks good. Run `git pull` before your next push,
because the workflows commit image tags to `main`.

To roll back an environment, `git revert` its latest `deploy(<env>):` commit.

Edits to `values.yaml` or the chart templates reach all environments at once.
Put a setting in `values-<env>.yaml` to change one environment only.

Deleting a file from `argocd/apps/` stops Argo CD managing that environment but
leaves its workloads running. Delete the namespace as well to remove them.

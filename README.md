# hello_api

A small Go API with `/` and `/healthz` on port 8080.

    git push -> GitHub Actions: test, build, push image to ghcr.io
             -> Actions commits the new image tag to hello_api_config
             -> Argo CD sees that commit and updates dev

The Helm chart, environments and promotion to stage and prod live in
[hello_api_config](https://github.com/kunwarsgujral/hello_api_config).

| Path | Purpose |
|---|---|
| `main.go`, `main_test.go` | The API and its tests |
| `Dockerfile` | Container image |
| `.github/workflows/ci.yaml` | Test, build, deploy to dev |

CI needs the `CONFIG_DEPLOY_KEY` Actions secret: the private half of a deploy
key with write access on hello_api_config.

Run it locally with `go run .`, and the tests with `go test ./...`.

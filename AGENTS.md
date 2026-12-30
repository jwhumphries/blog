# Blog

A Hugo site (`site/`, the [shiloh](https://github.com/jwhumphries/shiloh)
theme as a Hugo module) embedded in a small Go server (Echo v5, cobra,
viper, slog). The server serves the build with brotli variants made at
startup and exposes Prometheus metrics on a second port. It runs at
https://blog.johnhumphries.dev on fly.io.

## Commands

- `task dev` / `task dev:logs` / `task dev:stop`: `hugo server` with drafts on :1313.
- `task post NAME=my-slug`: a draft post from `site/archetypes/posts.md`.
- `task check`: Go lint and tests plus the Hugo build, through Dagger. Run it before pushing.
- `task lint`, `task test`, `task fmt`, `task generate`, `task build`, `task release`.
- `task release:tag TAG=vX.Y.Z` cuts a release; `task deploy:fly` and `task deploy:helm` deploy a published digest or chart. Never put secrets in `fly.toml`, `chart/values.yaml` or the Taskfile.
- Do not run hugo, npm or node on the host; use the containers or Dagger.

## Conventions

This app follows the app-base stack docs; read them before changing
structure, tooling or CI:

- [stack.md](https://github.com/jwhumphries/app-base/blob/main/docs/stack.md): versions, where each is pinned, how the pieces fit
- [conventions.md](https://github.com/jwhumphries/app-base/blob/main/docs/conventions.md): Go rules, and which lint rule enforces each
- [ci.md](https://github.com/jwhumphries/app-base/blob/main/docs/ci.md): the pre-push attestation and the reusable workflows
- [deploy-fly.md](https://github.com/jwhumphries/app-base/blob/main/docs/deploy-fly.md), [deploy-helm.md](https://github.com/jwhumphries/app-base/blob/main/docs/deploy-helm.md): releases and deploys

## Deviations from app-base

- No `frontend/`: the app-base `hugoDir` setting (`site`) builds the site into
  `internal/static/dist` and replaces the bun checks with `hugo-build`.
- Hugo runs in the official Hugo image, with its Node.js and npm (no bun).
  `site/hugo-docker-entrypoint.sh` installs shiloh's packages through
  `hugo mod npm pack`; `site/package.json` is generated and ignored.
- `site/config/_default/security.toml` allows `tailwindcss`: Hugo 0.172
  dropped it from the default exec allowlist.
- `site/go.mod` only pins Hugo modules; Renovate skips `go mod tidy` there.
- No database, no `/data` volume, no API.

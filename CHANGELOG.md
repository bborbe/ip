# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- chore: update github.com/bborbe/errors to v1.7.5, github.com/bborbe/http to v1.29.4, github.com/bborbe/run to v1.13.4, github.com/bborbe/sentry to v1.11.5, github.com/bborbe/service to v1.12.6

## v2.3.8

- fix: skip header values that are not valid IP addresses

## v2.3.7

- chore: update github.com/bborbe/errors to v1.7.4, github.com/bborbe/http to v1.29.3, github.com/bborbe/run to v1.13.3, github.com/bborbe/sentry to v1.11.4, github.com/bborbe/service to v1.12.5

## v2.3.6

- chore: update go module dependencies

## v2.3.5

- chore: update Go to 1.27.5 and github.com/bborbe/errors to v1.7.2, github.com/bborbe/http to v1.29.0, github.com/bborbe/run to v1.13.1, github.com/bborbe/sentry to v1.11.2, github.com/bborbe/service to v1.12.3

## v2.3.4

- chore: update github.com/bborbe/errors to v1.7.1, github.com/bborbe/http to v1.28.2, github.com/bborbe/run to v1.13.0, github.com/bborbe/sentry to v1.11.1, github.com/bborbe/service to v1.12.2

## v2.3.3

- chore: remove 25 stale vulnerability ignore IDs

## v2.3.2

- chore: remove the withdrawn advisory GO-2026-4923 (go.etcd.io/bbolt) from `VULNCHECK_IGNORE` and `.trivyignore`, including its CVE alias CVE-2026-33817
- ci: install a pinned, checksum-verified Trivy release instead of the retired `apt-key` repo helper, so `test` stops failing on Ubuntu 26.04 runners

## v2.3.1

- chore: update Go to 1.27.4 and github.com/bborbe/http to v1.26.34, github.com/bborbe/run to v1.11.11, github.com/bborbe/service to v1.11.3

## v2.3.0

- feat: `make build` resolves `BUILD_TARGET` from a bounded sun probe - sun when reachable, local docker as the fallback. An explicit `BUILD_TARGET` always wins, and the decision prints at parse time so it is visible under `make -n`

## v2.2.3

- chore: restate the do-not-merge contract in the gate workflow

## v2.2.2

- chore: update github.com/bborbe/errors to v1.6.6, github.com/bborbe/http to v1.26.32, github.com/bborbe/run to v1.11.10, github.com/bborbe/sentry to v1.10.7, github.com/bborbe/service to v1.11.2

## v2.2.1

- fix: fetch the trivy vulnerability DB from `ghcr.io/aquasecurity/trivy-db` instead of trivy's default `mirror.gcr.io`, which the agent sandbox's egress proxy denies — trivy does not fall back to its second default repository on a proxy deny, so `make precommit` failed with no findings and the update-go agent could never pass the gate

## v2.2.0

- fix: keep the rootless BuildKit build container startable. `allowPrivilegeEscalation: false` and `capabilities.drop: ["ALL"]` on that container stop `rootlesskit` from installing its uid/gid map (`newuidmap: operation not permitted`), so every cluster build died at startup; both are removed and the reason is recorded in `hack/build-job.yaml`. Also hardened the clone path: the token is scoped to its origin host, deleted on the error path as well as the success path, and refused over a non-https URL; `REF` can no longer be read as a git option; and `__CONTEXT__` is listed in the template's token table
- feat: build the image on a Kubernetes cluster with `make build BUILD_TARGET=<cluster> REF=<sha> VERSION=<tag>`, keeping the default local arm unchanged. `hack/build-cluster.sh`, `hack/cluster-alias.sh` and `hack/build-job.yaml` are vendored from `bborbe/agent-task-executor`
- chore: bump `golang.org/x/net` to v0.62.0 to clear `make vulncheck` — GO-2026-6860 and GO-2026-6866 are newly surfaced against v0.61.0 and present on master too, so this is a pre-existing advisory rather than a change in this PR

## v2.1.8

- chore: update Go to 1.27.3

## v2.1.7

- chore: update github.com/bborbe/sentry to v1.10.5, github.com/bborbe/service to v1.11.0

## v2.1.6

- chore: update go module dependencies

## v2.1.5

- chore: update Go to 1.27.2 and github.com/bborbe/errors to v1.6.3, github.com/bborbe/http to v1.26.30, github.com/bborbe/run to v1.11.2, github.com/bborbe/sentry to v1.10.4, github.com/bborbe/service to v1.10.16, github.com/prometheus/client_golang to v1.25.0

## v2.1.4

- fix: bump `osv-scanner` to v2.6.0 and `golang.org/x/net` to v0.60.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. `x/net` v0.58.0 carries `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.

## v2.1.3

- chore: update Go to 1.27.1 and github.com/bborbe/http to v1.26.26, github.com/bborbe/service to v1.10.13

## v2.1.2

- chore: update github.com/bborbe/run to v1.10.2, github.com/bborbe/sentry to v1.10.1, github.com/bborbe/service to v1.10.11

## v2.1.1

- chore: update github.com/bborbe/errors to v1.6.0, github.com/bborbe/http to v1.26.25, github.com/bborbe/run to v1.10.1, github.com/bborbe/sentry to v1.10.0, github.com/bborbe/service to v1.10.10

## v2.1.0

- feat: opt into `autoMerge.trivial` for mechanically-trivial update PRs

## v2.0.11

- chore: update github.com/bborbe/errors to v1.5.21

## v2.0.10

- chore: update go module dependencies

## v2.0.9

- chore: update Go to 1.27.0 and github.com/bborbe/errors to v1.5.20, github.com/bborbe/http to v1.26.24, github.com/bborbe/run to v1.9.37, github.com/bborbe/sentry to v1.9.27, github.com/bborbe/service to v1.10.9

## v2.0.8

- exclude no-fix docker/containerd advisories in checker config (GO-2026-4883/4887/5064/5338/5622/5932 v1 no-fix)
## v2.0.7

- Migrate to tools.env + Makefile @version pattern; remove tools.go and obsolete replace block. go.mod reduced from 478 to 48 lines (errcheck folded into golangci-lint per go-tools-versioning guide).

## v2.0.6

- chore(security): bump Go toolchain 1.26.5 -> 1.26.6 in `go.mod` and Dockerfile (stdlib GO-2026-5026 / GO-2026-5972 / GO-2026-6090 / GO-2026-6218)
- chore(security): bump `golang.org/x/mod` v0.37.0 -> v0.40.0 (GO-2026-6179 / GO-2026-6180, CVE-2026-56864 / CVE-2026-56865)
- chore: update `golang.org/x/*` — `crypto` v0.53.0 -> v0.55.0, `net` v0.56.0 -> v0.58.0, `sync` v0.21.0 -> v0.22.0, `sys` v0.46.0 -> v0.47.0, `term` v0.44.0 -> v0.45.0, `text` v0.39.0 -> v0.41.0, `tools` v0.47.0 -> v0.49.0, `telemetry`

## v2.0.5

- fix(deps): bump go-git/go-git/v5 to v5.19.2 (GHSA-hc8v-wwc9-vgxm, GHSA-qgq7-7hm3-q39j)
- fix(deps): bump google.golang.org/grpc to v1.82.1 (GHSA-hrxh-6v49-42gf)

## v2.0.4

- fix(deps): bump x/text v0.39.0 (CVE-2026-56852) + Go 1.26.5 (GO-2026-5856); suppress unreachable/unfixable transitive CVEs (containerd, x/crypto/openpgp)

## v2.0.3

- Bump Go base image to 1.26.2 and Alpine to 3.23
- Update bborbe/* dependencies (errors, http, run, sentry, service, argument, collection, etc.)
- Update golangci-lint to v2.11.4 and simplify linter config
- Update osv-scanner, gosec, and other tooling dependencies
- Add new CVE ignores for bbolt and aws-sdk-go-v2 vulnerabilities

## v2.0.2

- Bump indirect dependencies (docker, containerd, moby, opentelemetry, golang.org/x/*)
- Add replace directives for charmbracelet/x/cellbuf, denis-tingaikin/go-header, nunnatsa/ginkgolinter/types, opencontainers/runtime-spec
- Update go-git, ssh_config, klauspost/compress, and various other indirect deps

## v2.0.1

- chore: verify project health — all tests pass, linting clean, precommit succeeds

## v2.0.0

### Breaking Changes

- Removed `ip-client` command
- Changed to modern service patterns

### Added

- Prometheus metrics (`ip_requests_total`)
- Health check endpoint (`/healthz`)
- Readiness endpoint (`/readiness`)
- Graceful shutdown support
- GitHub Actions CI
- OSV vulnerability scanning
- golangci-lint

### Changed

- Migrated from `dep` to Go modules
- Updated to Go 1.26
- Migrated from `flagenv` to `bborbe/argument` (via `bborbe/service`)
- Migrated from `gracehttp` to `bborbe/run`
- Modernized project structure (go-skeleton style)
- Simplified to single Dockerfile
- Updated all dependencies

### Removed

- `ip-client` command (unused)
- Vendored dependencies
- Legacy `Gopkg.toml`/`Gopkg.lock`

## v1.1.0

- Initial tagged release

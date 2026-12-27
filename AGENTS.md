# AGENTS.md

This file is for the coding agent working in this repo. Read it at the start of a session.

## What this repo is

**Hermetarium** is the product that starts habitats. Spec: [SPEC.md](SPEC.md). Words: [GLOSSARY.md](GLOSSARY.md).

An inhabitant boots inside an OCI image and may change that world freely. It cannot leave. The wall is outside the image (weak `runc` / Docker, or strong Firecracker). The supervisor owns the only network path (Squid) and the I/O log.

Not a per-command sandbox. Do not implement this as DeepSeek-style `ctx.sandbox` subprocess wrapping on the host.

## How to work here

- Reference environment: `nix/reference-env` (Go and GNU make) is binding for build and test. Run `nix develop ./nix/reference-env -c make test`. `flake.lock` is committed; Dependabot updates it as `fix(deps):`, which cuts a patch release of hermetarium and porter: CI builds both release binaries inside `nix/reference-env` with its Go toolchain, so the Nix lock is a release input. KVM for the strong-wall tests is a host device, not part of this shell. Nix (capitalized) is the Nix package manager, not the German word "nix" ("nothing"): in repos with this reference environment, install and use Nix on the machine for local builds and tests. Downloading the environment's derivations into `/nix/store` via `nix develop` is expected and wanted for these local builds and tests. `-c` takes a single executable, so use `bash -c '...'` for shell syntax.
- Layout is **one directory per process**: `supervisor/`, `firecracker-scripts/`, plus `examples/` (stand-in loops), `inhabitants/` (official CLIs), `porter/` (HTTP adapter for those CLIs), and `tests/`. Each example/inhabitant is a pair: Dockerfile plus `squid.conf` for the wall.
- **Supervisor is Go**: native binary, module `github.com/pihme/hermetarium`, stdlib-first, `os/exec` Docker/Firecracker/Squid. Do not import their SDKs unless exec is proven insufficient. Do not rewrite the supervisor in TypeScript, Rust, JVM, .NET, or a WASM-only runtime.
- **Logged path is Squid**, spawned as a sibling (GPLv2 stays in Squid; do not link it). Policy is a **per-habitat ACL file**. Parked: `external_acl_type`, Envoy/xDS, OPA, replacing Squid.
- CLI name is `hermetarium` in full, never `herm`.
- Firecracker scripts are embedded. The directory is `firecracker-scripts/`. Squid is a local image built from `supervisor/squid/Dockerfile` (public `ubuntu/squid` plus Ubuntu `squid-openssl`). `create --acl FILE` copies that Squid config into the instance dir and mounts it. Wall configs live next to the habitat Dockerfile (`examples/*/squid.conf`, `inhabitants/*/squid.conf`). Data dir is `HERMETARIUM_ROOT`, else this checkout, else XDG. Probe and vendor-mock are test sidecars.
- **Versions:** two semver artifacts, tagged independently. [Conventional Commits](https://www.conventionalcommits.org/): `feat:` minor, `fix:`/`perf:` patch, `feat!:`/`fix!:` or a `BREAKING CHANGE:` footer major (minor while the version is 0.x); `docs:`, `test:`, `chore:`, `ci:` do not bump. A commit only bumps the artifact whose paths it touches:

  | Artifact | Tag | Bumped when the commit touches |
  | --- | --- | --- |
  | hermetarium | `hermetarium/vX.Y.Z` | `supervisor/`, `firecracker-scripts/`, `go.mod`, `Makefile`, `nix/reference-env/flake.lock` |
  | porter | `porter/vX.Y.Z` | `porter/`, `nix/reference-env/flake.lock` |

  Docs, tests, examples and inhabitants alone do not bump. After CI on a push to `main`, `.github/scripts/release.py` creates the GitHub Release and attaches a linux-amd64 binary.
- **Release 1.0** (or any chosen version): an empty commit with one footer per artifact, naming it: `Release-As: hermetarium@1.0.0` and/or `Release-As: porter@1.0.0`, e.g. `git commit --allow-empty -m "chore: release 1.0" -m "Release-As: hermetarium@1.0.0"`. A bare `Release-As: 1.0.0` names no artifact and is ignored with a warning. It releases by itself, regardless of type or paths; upwards only (a version at or below the current one is ignored with a warning). Only use it when the maintainer decided the version.
- **Dependabot** (`.github/dependabot.yml`): Go modules `fix(deps):` (hermetarium patch release), the Nix lock (`nix/reference-env/flake.lock`, release input of both binaries) `fix(deps):` (hermetarium and porter patch release), GitHub Actions `ci(deps):`, example/inhabitant base images `chore(deps):` (no release). Never merge a Dependabot PR on green CI alone. Dependabot PRs arrive with `ready-for-maintainer` (set by `.github/dependabot.yml`); Maintainer reviews the content and sets `ready-for-qa`; QA merges (squash, keep the Dependabot title). Decisions go to the owner with `ready-for-human`. No Dependabot PRs are handed on during a release. Release PRs from 1.0.0 on are merged only by the owner. Details: `docs/agents/team.md`.
- **Changes on main:** keep them small; `make test` should pass on linux-amd64 with Docker and KVM.
- Outside pull requests are not accepted (see `CONTRIBUTING.md`); issues are.
- Inhabitant images carry a static guide at `/etc/hermetarium/day-one.md` (`inhabitants/day-one.md`, `COPY`-ed by each Dockerfile) and a CA-trust login profile at `/etc/profile.d/hermetarium-ca.sh` (`inhabitants/profile.d-ca.sh`). When a change alters what happens inside an image (build contract, nested Docker, the gate certificate), amend that guide too. `tests/inhabitants` `TestDayOneGuide` reads both back out of each built official image (claude-code, grok-build, opencode, and pi) and checks that the profile exports `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE`, `GIT_SSL_CAINFO`, and `PIP_CERT` to `/etc/ssl/hermetarium-mitm.crt`.
- `examples/` = stand-in inhabitant images (echo, agentd). `inhabitants/` = official `claude` / `grok`, plus optional `opencode` and `pi`. `tests/` holds integration tests, vendor-mock, and probe. Do not add Universal APP / TypeScript host / scanners until asked.
- Prefer small, reversible files. Hello-world is both walls, fail-closed egress, probe, I/O log, inbound echo (`examples/echo/`). Coding-agent stand-in is one `examples/agentd/` image, not three vendor-named copies.
- License: **PolyForm Noncommercial 1.0.0** (`LICENSE`). Source-available, not OSI Open Source. Do not relicense to Apache/MIT/GPL.

## Do not invent

- Supervisor shape beyond the CLI (Compose, Kubernetes, …)
- Habitat persistence (ephemeral vs long-lived)
- TLS bodies in the I/O log (metadata-only vs opt-in MITM)
- Squid `external_acl_type` / OPA / a different proxy

Decided in SPEC.md (do not reopen): API keys must not live in the inhabitant image; they go in the host-side ACL passed to `create --acl`. Both walls boot the same OCI image.

## Verify before claiming

- Run the command and cite its actual output; do not infer a result from reading code. For a bug fix, check that the test fails without the fix. State explicitly what could not be verified instead of implying it passed.
- After any push, run `git rev-list --count origin/<branch>..HEAD` and report the branch as pushed only when it prints `0`.
- Before `git reset --hard` or `git rebase`, record `git rev-parse HEAD`, so committed work is not lost.

## Team rules

Labels: `needs-triage`, `needs-info`, `needs-input`, `ready-for-maintainer`, `ready-for-development`, `ready-for-qa`, `ready-for-human`, `wontfix`, plus `bug` / `enhancement`. `ready-for-maintainer` is for Maintainer (website, docs fixes, smaller changes), `ready-for-development` is for Developer (larger feature and code work), and `ready-for-qa` is for QA. Team roles, labels, handover, merging and release mode: `docs/agents/team.md` (same in every repo; change it in presets first). See `docs/agents/triage-labels.md`.

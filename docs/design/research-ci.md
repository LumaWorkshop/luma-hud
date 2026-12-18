# CI and testing research

How Luma HUD is built, checked and tested on every platform it ships for:
what runs where, what it costs, what GitHub allows, and what is still
missing. Gathered from 2026-12-17. **Draft.** What is agreed is marked
so; the rest is open. Dead ends are recorded on purpose.

## What it must cover

Luma HUD ships prebuilt for four platforms, and the one-line installer runs
in whatever `sh` the machine has:

| Platform | Binary | `sh` people have |
|---|---|---|
| macOS, Apple silicon | `darwin_arm64` | zsh's `sh`, bash 3.2 |
| macOS, Intel | `darwin_amd64` | the same |
| Linux, amd64 | `linux_amd64` | dash (Debian, Ubuntu), bash, busybox (Alpine) |
| Linux, arm64 | `linux_arm64` | the same |

Also: a shell under Rosetta on Apple silicon, which reports itself as Intel
and must still get the arm64 build ([research-installer.md](research-installer.md)).

## What runs today

| Workflow or script | When | Does |
|---|---|---|
| `scripts/check` | By hand, after every change (CLAUDE.md) | Build, vet, tests, golangci-lint, gofmt, shellcheck on `install.sh`; refreshes the clone's `bin/luma-hud` |
| `.github/workflows/release.yml` | A `v*` tag is pushed | GoReleaser builds the four archives, `checksums.txt` and attaches `install.sh`; `actions/attest` attests them ([research-checksums.md](research-checksums.md)) |
| `.github/workflows/release-check.yml` | The release workflow succeeds, or by hand for any version | Installs the release with the published line on each platform and checks it (below). Agreed 2026-12-17. |
| `.github/workflows/ci.yml` | A pull request, or a push to `main` | `scripts/check` on Linux. Agreed 2026-12-17. |

**Before `ci.yml`, nothing ran on a merge**: a change that skipped
`scripts/check` could reach `main` untested, though ADR-0007 assumed CI
with a pinned linter. See *CI on merges*.

## The release check

Agreed with the maintainer on 2026-12-17.

| Job | Runner | Checks |
|---|---|---|
| macOS, Apple silicon | `macos-latest` | Installs with the published line and `LUMA_HUD_VERSION`; `luma-hud --version` and `hud --version` match; a render draws `Opus 5.5 ░░░░░░░░ --%` |
| macOS, Intel | `macos-15-intel` | The same |
| Linux, amd64 | `ubuntu-latest` | The same |
| Linux, arm64 | `ubuntu-24.04-arm` | The same |
| Alpine, busybox `sh` | `alpine:3.20` container on `ubuntu-latest` | The same, without `hud` |

- **It starts from the release workflow finishing**, not from the release
  being published. GitHub does not let an event made with a workflow's own
  `GITHUB_TOKEN` start another workflow, so the "release published" event
  from GoReleaser would never fire it. `workflow_run` on the release
  workflow is allowed, and its `head_branch` is the tag that was built.
- **No third-party actions**, only `curl` and the installer, so there is
  nothing to pin.
- **It tests after publishing.** A broken release is public for the few
  minutes until the check fails. Testing before publishing belongs with CI.

What it would print:

```
release-check  v0.1.5
  ✓ macOS, Apple silicon    installed v0.1.5, rendered
  ✓ macOS, Intel            installed v0.1.5, rendered
  ✓ Linux, amd64            installed v0.1.5, rendered
  ✓ Linux, arm64            installed v0.1.5, rendered
  ✓ Alpine, busybox sh      installed v0.1.5, rendered
```

### When a job is cancelled before it starts

Seen on v0.2.1, 2026-12-18. The Apple silicon job sat queued for about 15
minutes, then GitHub cancelled it, with no steps run. The other four
passed. GitHub's annotations:

```
The job was not acquired by Runner of type hosted even after multiple attempts
Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times.
```

**Not a fault in the workflow or the release.** `macos-latest` is a label
GitHub provides, the same job passed for v0.2.0, and re-running it with
nothing changed passed. A wrong label fails at once with an error about
the label; this queues, then gives up. Apple silicon runners are GitHub's
scarcest, so it may happen again.

**How to tell:** the job is `cancelled`, not `failure`, and has no steps.
The run as a whole reports `failure`, so read the jobs, not the run.

**What to do:** re-run only that job, then confirm it passed.

```
gh run rerun <run-id> --failed
```

While waiting, the release can be checked by hand on an Apple silicon
machine: download the archive and `checksums.txt`, check the sum, run
`--version` and a render, and `gh attestation verify` the archive. Done
for v0.2.1 before the re-run passed.

## What it costs

From GitHub's billing documentation, read 2026-12-17:

- **Public repositories: free.** "Use of the standard GitHub-hosted runners
  is free and unlimited on public repositories." Luma HUD's repository is
  public. The standard runners include `ubuntu-24.04-arm`, `macos-latest`
  (arm64), `macos-15` and `macos-15-intel`.
- **Private repositories** on the Free plan get $12 of usage a month,
  "a monetary amount, not a fixed number of minutes": about 2,000 minutes
  of 2-core Linux. Per minute, Linux x64 is $0.006, Linux arm64 $0.005,
  Windows $0.010, **macOS $0.062**, so a macOS minute costs about ten Linux
  minutes. This is how free quotas usually run out: macOS jobs on a
  private repository.
- **Larger runners are billed**, even on public repositories. Luma HUD uses
  none.
- **Not found in the pages read:** limits on concurrent jobs, job length,
  or artifact and cache storage for public repositories. They would be in
  GitHub's runner reference; at five short jobs a release they do not
  come into play.

**For scale:** the release check is five jobs of about two minutes per
release. On this repository, nothing. On a private one, about $0.15 a
release, almost all of it the two macOS jobs.

**For other projects:** on a private repository, keep macOS jobs to
releases, not every push; on a public one, test every platform freely.

## Testing by hand, so far

Before the release check, each release's install was tested by hand,
recorded in [research-installer.md](research-installer.md):

| What | How | Covered |
|---|---|---|
| The installer's cases: first install, re-run, older version, missing version, a tampered archive, a link in the way, another `hud`, another status line | A copy of `install.sh` pointed at a GoReleaser dry run's files with `file://`, in a temporary home folder | macOS, Apple silicon |
| The real install of v0.1.3 | The published line, in a temporary home folder | macOS, Apple silicon |
| Linux | The published line in fresh Debian 12 and Alpine 3.20 containers, arm64 native and amd64 emulated | Linux, both architectures, dash and busybox |
| Rosetta | Not tried: the machine had no Rosetta | |
| macOS, Intel | Not tried | |

The release check replaces the last three rows' manual runs, and covers
macOS Intel on a real machine for the first time.

**First run, 2026-12-17, by hand against v0.1.5:** all five jobs passed,
each installing v0.1.5 with the published line and drawing
`Opus 5.5 ░░░░░░░░ --%`. The first test of the Intel macOS build and of
Linux arm64 on a real machine rather than emulated. Rosetta is still
untried.

## CI on merges

**Agreed with the maintainer on 2026-12-17:**

| When | Runs | Where |
|---|---|---|
| A pull request, or a push to `main`, which is what a merge is | `scripts/check`: unit tests and the whole check | Linux, `.github/workflows/ci.yml` |
| A release | Every platform | `release-check.yml` |
| Anything more | Not now | |

`ci.yml` runs the same `scripts/check` a maintainer runs by hand, with
golangci-lint installed at the version the script names, read from the
script itself so there is one place to change it. Branches other than
`main` are checked when a pull request is opened from them, not on every
push. More would cost no money on a public repository; the cost is
waiting and moving parts, and it stays out until something calls for it.

**Weighed and left for later**, each with its trigger:

| Later | What it adds | When |
|---|---|---|
| Tests on macOS on each merge | Catches code that works on Linux but not macOS before release | A macOS-only bug reaches a release |
| A gate inside the release workflow | A snapshot build installed with `install.sh` on macOS and Linux before GoReleaser publishes, so a broken release never goes out | A broken release reaches people, or Luma HUD has real users |
| Releases waiting on CI | A tag on a failing commit never becomes a release | With the gate |
| Every push to any branch | Branches checked before a pull request | Branches start living long |

The first lean, kept for the record, was to check every push to any
branch, run the tests on macOS each time, and gate releases; the
maintainer kept it to merges and releases.

What the fuller version would do, as recorded before it was cut back:

1. **`scripts/check` on every push and pull request**, on Linux, with
   golangci-lint at the version `scripts/check` names (ADR-0007: "The
   golangci-lint version is pinned in CI").
2. **The tests on macOS too**, since the binary runs there and paths and
   file systems differ. Free on a public repository.
3. **The installer before release:** build with `goreleaser release
   --snapshot`, then run `install.sh` against those files with `file://`,
   as was done by hand, on each platform. This closes the gap the release
   check leaves open.
4. **shellcheck** on `install.sh` in CI, where `scripts/check` skips it
   when it is not installed.

Open: whether the macOS test job runs on every push or only on pull
requests and tags; whether the before-release installer test runs on every
push or only on tags.

## Dead ends

| Dropped | Was | Why |
|---|---|---|
| A local `scripts/test-install` in Docker | Run the published line in Linux containers by hand | Linux only, no macOS; easy to forget; needs Docker running. The release check does it on real machines, automatically. Kept as a fallback for testing installer changes offline. |
| Starting the release check on "release published" | `on: release: types: [published]` | GoReleaser publishes with the workflow's own token, and events made with it cannot start other workflows |

# Release integrity research

How someone installing a release can trust that what they downloaded is
what the project built: the risks, every common way to guard against them,
what each costs to set up and to check, and what Luma HUD does. Gathered
on 2026-12-17. **Draft.** Written to be reused: the options and the guide
at the end hold for any project that ships binaries from GitHub, not only
this one. Dead ends are recorded on purpose.

## Ways a release can be tampered with

Every way a release can reach someone in a form the project did not
intend, numbered so other documents can cite them, such as "guards T14".
Grouped by where in the chain it happens, from the code to the machine it
runs on. The examples are public incidents.

### In the source

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T1 | Malicious commit from a taken-over account | Stolen password, session or token pushes code as a maintainer | 2021: commits pushed to PHP's own Git server under core developers' names | Two-factor authentication; signed commits; required review on the default branch |
| T2 | Malicious change merged in review | Hidden in a large or helpful-looking change, or by a contributor who earned trust over time | 2024 xz: a long-trusted co-maintainer | Review; small changes; no single person able to release alone |
| T3 | Release tarball differs from Git | The published source archive has code the repository does not | 2024 xz: the backdoor's trigger was only in the release tarballs | Build only from the tagged commit; attestations name the commit |
| T4 | Tag moved after release | The version tag is pointed at another commit, so a later build of "the same version" differs | 2025 `tj-actions/changed-files`: its tags were moved to a malicious commit | Immutable releases; tag protection rules; the Go checksum database |
| T5 | Release tagged from an unreviewed commit | A tag on a branch or commit that never passed review | | Tag rules limiting who may push `v*` tags; release only from the default branch |

### In the dependencies

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T6 | A dependency's new version is malicious | Its maintainer is taken over, or hands the project to someone hostile | 2018 `event-stream`: a new maintainer added code that stole wallets; 2021 `ua-parser-js`: a hijacked account published malicious versions | Few dependencies; pinned versions (`go.sum`); reviewing upgrades |
| T7 | A look-alike dependency | A typo or similar name pulls in an attacker's module | 2025: a Go module typosquatting BoltDB, kept available by the module proxy's cache | Few dependencies; checking each new one |
| T8 | A build tool is compromised | The compiler, GoReleaser, or a tool downloaded during the build | | Tools pinned to exact versions; official sources only |

### In the build

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T9 | A third-party CI action is compromised | An action used by tag runs new, malicious code | 2025 `tj-actions/changed-files`: secrets printed into logs of every workflow using it | Actions pinned by commit; few actions; official ones preferred |
| T10 | The release workflow is changed | Someone with write access, or a pull request from a fork under `pull_request_target`, makes the workflow build or upload something else | 2024 Ultralytics: a crafted pull request led to malicious packages on PyPI | Required review for workflow changes; never `pull_request_target` with untrusted code; attestations name the workflow |
| T11 | CI secrets stolen | A token or key leaks from a workflow, enabling T14, T17 and T19 later | The `tj-actions` incident above | Least-privilege permissions; short-lived tokens (OIDC) over stored secrets; few secrets |
| T12 | The build cache is poisoned | A cache written by an untrusted run is restored into the release build | 2024 Ultralytics, as above | No caches in release workflows, or caches only from trusted branches |
| T13 | The build machine is compromised | Malware on the runner or the machine building releases | 2020 SolarWinds: the build system inserted a backdoor into signed updates | GitHub-hosted runners, fresh each run; never building releases on a personal machine; SLSA Build Level 3 |

### In publishing

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T14 | Release files replaced | A leaked token or taken-over account swaps the binaries after the build | | Attestations; immutable releases |
| T15 | Checksums replaced with them | The attacker rewrites `checksums.txt` to match | | Attestations; immutable releases. Checksums alone never guard this. |
| T16 | Release deleted and made again | Same tag, new files | | Immutable releases (the tag cannot be deleted while the release exists) |
| T17 | A signing key stolen | A GPG key or Apple certificate signs the attacker's build | 2020 SolarWinds: malicious updates carried a valid signature | Keyless signing (attestations, cosign keyless); keys kept out of CI where possible |

### In distribution

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T18 | The installer script is changed | The `curl \| sh` script fetches or runs something else | 2021 Codecov: a changed uploader script sent people's secrets out | A short, readable script in the repository; served from a tag, never a moving branch; it checks checksums |
| T19 | A package recipe is changed | A Homebrew tap's URL and checksum point at another file | | Tap tokens limited to one repository; a tap per organization ([research-homebrew.md](research-homebrew.md)) |
| T20 | A fake project | A look-alike organization, repository or package name | The 2025 BoltDB typosquat above | Install commands only from the project's own README; verifying with `--repo` |
| T21 | The download page or README changed | Links point at an attacker's file | 2016 Linux Mint: a hacked website linked to a backdoored ISO | Attestations checked against the real repository, not a link; two-factor authentication |
| T22 | A mirror or proxy serves other bytes | A cache or mirror between the project and people | | The Go checksum database for `go install`; HTTPS from GitHub; attestations |
| T23 | Network tampering | Someone in the middle changes the download | | HTTPS everywhere; never `http://` in an installer |

### On the machine

| # | Way | How | Example | Guarded by |
|---|---|---|---|---|
| T24 | A bad later release installs itself | An installer or updater takes "latest" without checks, so one compromised release reaches everyone | | Updates checked like first installs; nothing updates silently |
| T25 | Downgrade to an old, flawed version | Someone is steered to a version with a known hole | | Release notes that name security fixes; `doctor` could warn of an old version |
| T26 | Local tampering after install | A writable install folder, or another `hud` earlier on `PATH` | | Install into the user's own folders with normal permissions; `doctor` shows which binary runs |

### At a glance

| Stage | Ways | Most likely for a small project |
|---|---|---|
| Source | T1 to T5 | T1, through a taken-over account |
| Dependencies | T6 to T8 | T6 |
| Build | T9 to T13 | T9 and T11, through third-party actions |
| Publishing | T14 to T17 | T14, after a leaked token |
| Distribution | T18 to T23 | T18 for `curl \| sh` projects |
| On the machine | T24 to T26 | T26 |

## The options

### What each one protects against

| Option | Corrupted download | Files swapped (T14, T15) | Tag moved (T4, T16) | Build compromised (T8 to T13) | Source compromised (T1 to T3, T6) |
|---|---|---|---|---|---|
| Nothing | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Checksums file** (`checksums.txt`) | ✅ | ❌ the attacker rewrites it too | ❌ | ❌ | ❌ |
| **GitHub build attestations** | ✅ | ✅ a swapped file has no attestation | ✅ names the commit built | Partly: names the workflow, so a changed workflow shows | ❌ attests what was built, not that it was good |
| **GitHub immutable releases** | ✅ with `gh release verify-asset` | ✅ files cannot change after publishing | ✅ the tag cannot move or be deleted | ❌ | ❌ |
| **Cosign signatures**, keyless | ✅ | ✅ | ✅ names the commit | Partly, as attestations | ❌ |
| **GPG signatures** | ✅ | ✅ if the key is safe | ❌ | ❌ | ❌ |
| **SLSA Build Level 3** (reusable workflow) | ✅ | ✅ | ✅ | ✅ mostly: the build is isolated from the calling workflow | ❌ |
| **Pinning actions by commit** | | | | ✅ against a moved action tag | |
| **Go checksum database** (for `go install`) | ✅ | n/a | ✅ a changed tag is refused | ❌ | ❌ |
| **macOS signing and notarization** | ✅ | ✅ | ❌ | ❌ | Partly: Apple scans for known malware |
| **SBOM** (a list of what went in) | ❌ | ❌ | ❌ | ❌ | Helps find a known-bad dependency later |

### What each one costs

| Option | Effort to set up | Effort each release | Money | Who checks it, and how |
|---|---|---|---|---|
| Checksums file | Minutes; GoReleaser writes it by default | None | Free | Anyone: `shasum -a 256 -c checksums.txt`. Installers check it automatically. |
| **GitHub build attestations** | About six lines of workflow; no keys | None | Free on public repositories; private ones need GitHub Enterprise Cloud | Anyone with `gh`: `gh attestation verify <file> --repo <owner>/<repo>` |
| **GitHub immutable releases** | One setting, per repository or per organization; the release must be published only after its files are attached | None, once the flow is right | Not stated in the docs read | Anyone with `gh`: `gh release verify <tag>`, `gh release verify-asset <tag> <file>` |
| Cosign, keyless | A workflow step and the cosign tool | None | Free | People who install cosign and run a long `cosign verify-blob` line |
| GPG | A key, kept secret and backed up, rotated when it leaks | Signing in CI with the key as a secret | Free | People who import the key and trust it; few do |
| SLSA Build Level 3 | Moving the build into a reusable workflow, or using the SLSA generator | None | Free | The same tools as attestations, or `slsa-verifier` |
| Pinning actions by commit | Look up each action's commit once | Update the pins when upgrading | Free | Nobody needs to; it protects the build |
| Go checksum database | Nothing: on by default for public modules | Never move or delete a tag | Free | Automatic in `go install` |
| macOS signing and notarization | Apple Developer account, certificates as CI secrets, GoReleaser's `notarize` | None once set up | 99 USD a year | Automatic: macOS checks it on first run |
| SBOM | A workflow step (syft, or GoReleaser's `sboms`) | None | Free | Security tooling, rarely people |

### Facts behind the tables

- **Attestations** are signed with a short-lived Sigstore certificate tied
  to the workflow run, so there is no key to keep. GitHub: "Artifact
  attestations by itself provides SLSA v1.0 Build Level 2", and "Reusable
  workflows can provide isolation between the build process and the
  calling workflow, to meet SLSA v1.0 Build Level 3." GitHub now points new
  workflows at `actions/attest`; `actions/attest-build-provenance` is a
  wrapper around it since v4. Its `subject-checksums` input attests every
  file named in a checksums file in one step.
- **Immutable releases**: once published, the tag "is locked to a specific
  commit, cannot be changed, and cannot be deleted while the release
  exists", and "release assets cannot be modified or deleted". Title and
  notes can still be edited. Publishing "automatically generates a release
  attestation". Assets cannot be added after publishing, so GitHub's
  order is: create the release as a draft, attach every file, then
  publish. It applies only to releases made after it is turned on.
- **GoReleaser and immutable releases**: "all GitHub releases start as
  drafts while artifacts are uploaded", so a release GoReleaser creates is
  published only once its files are attached. Its `preflight` check
  (v2.18) stops a release early when "the current tag is already published
  as an immutable release that cannot be updated". A release created by
  hand *before* GoReleaser runs is published empty, and immutability then
  blocks the upload.
- **The Go checksum database** records what each public module version
  contains, so `go install …@v1.2.3` gets the same bytes for everyone.
  Go's module reference: "Once a tag is created, it should not be deleted
  or changed to a different revision. … If a tag is modified, clients may
  see a security error when downloading it."
- **A checksums file from the same release as the files proves nothing
  about who made them.** It is only as trustworthy as the place it came
  from. This is the gap attestations and immutable releases close.

## How the layers fit

The options are not rivals. A sound release for a small project stacks
cheap ones:

| Layer | Covers | For Luma HUD |
|---|---|---|
| HTTPS from GitHub | Network tampering | Given |
| Checksums file | Corrupted downloads; what installers check | **Done**, GoReleaser |
| Actions pinned by commit, least-privilege permissions | A moved action tag in the build | **Done**, `release.yml` |
| Build attestations | Swapped files; which commit and workflow built a file | **Done**, approved 2026-12-17, from the next release |
| Immutable releases | Swapped files and moved tags, enforced by GitHub | **After the MVP**, after Homebrew: see below |
| Go checksum database | Changed tags for `go install` | Given; never move a published tag |
| macOS signing | macOS trust, and Homebrew casks | Not needed by the one-line installer; with Homebrew, after the MVP |
| SLSA Build Level 3 | An isolated build | Not now: more than a small project needs |
| SBOM | Finding a bad dependency later | Not now: one dependency, Cobra |

**What people actually check.** Few people verify anything by hand.
What matters is what tools check without being asked: installers check
checksums, macOS checks signatures, `go install` checks the checksum
database. Attestations and immutable releases matter most to people who
audit, to security tooling, and after an incident, when they show what
was and was not built by the project.

## What Luma HUD does

Agreed with the maintainer on 2026-12-17: **checksums and GitHub build
attestations**, in `.github/workflows/release.yml`, from the next tagged
release. `actions/attest` v4.2.2 attests every archive in
`checksums.txt`. Anyone can check a download with:

```sh
gh attestation verify luma-hud_0.1.3_darwin_arm64.tar.gz --repo LumaWorkshop/luma-hud
```

The one-line installer, when built, checks the checksum; it can also run
`gh attestation verify` when `gh` is installed.

## Open

1. **Immutable releases.** One setting, and it would close swapped files
   and moved tags for good. It needs the release flow changed first:
   `maintainers.md` creates the release notes with `gh release create`,
   which would publish an empty release that immutability then locks.
   GoReleaser would create the release instead, and the notes be added
   with `gh release edit`, which immutability allows. Moved to the
   roadmap's *After the MVP*, after Homebrew, by the maintainer on
   2026-12-17. Lean, for then: turn it on, with that flow.
2. **Whether the installer runs `gh attestation verify`** when `gh` is
   present, or leaves it to people who want it. Decided with the
   installer.

## A guide for other projects

| The project | Do at least |
|---|---|
| Any project shipping binaries | Checksums; actions pinned by commit; least-privilege workflow permissions |
| Public, on GitHub Actions | Add build attestations: six lines, free, no keys. Turn on immutable releases with a draft-then-publish flow. |
| Installed with `curl \| sh` | Keep the script in the repository, short and readable; have it check checksums; serve it from a tagged path, never a moving branch |
| Shipping to macOS outside `curl` or `go install`, such as Homebrew casks | Sign and notarize, or accept the quarantine workaround knowingly ([research-homebrew.md](research-homebrew.md)) |
| Used by many, or by organizations with audits | SLSA Build Level 3, an SBOM, and published verification steps |
| Private repositories | Attestations need GitHub Enterprise Cloud; cosign keyless works on any plan |

## Dead ends and corrections

- **`actions/attest-build-provenance`.** The action first planned. It is
  now a wrapper; `actions/attest` is what GitHub points new workflows at.
- **"Checksums prove where a file came from."** They do not when they
  ship beside the file. Stated plainly above because it is the usual
  misunderstanding.

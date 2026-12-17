# Homebrew research

How Luma HUD installs through Homebrew: where the tap lives, what kind of
recipe goes in it, how macOS treats an unsigned binary, and how `hud` gets
created. Gathered on 2026-12-17. **Draft.** What is agreed is marked so;
the rest is open. Dead ends are recorded on purpose.

Homebrew is one of the front doors in [release-plan.md](release-plan.md),
*How people install Luma HUD*. It stands on the release binaries, which
GoReleaser builds in GitHub Actions on every version tag (agreed
2026-12-17, from v0.1.3 on).

## How Homebrew installs from a project

There are two routes. A project's own tap needs no commit to Homebrew's
repositories.

| Route | What the project does | What a person types | Notes |
|---|---|---|---|
| **Its own tap** | Keeps a public repository named `homebrew-tap` under its GitHub owner; the release writes the recipe into it | `brew install lumaworkshop/tap/luma-hud` | Nothing is sent to Homebrew, and nobody reviews it. `brew` adds the tap by itself on first install. |
| Homebrew's main collection, `homebrew-core` | Opens a pull request to Homebrew's repository; their maintainers review it and then build it from source | `brew install luma-hud` | Only for projects with a public following, judged by stars, forks or watchers. Not for a new project. Popular tools often graduate here from their own tap. |

A tap is always addressed by its GitHub owner: the repository
`github.com/<owner>/homebrew-tap` is `<owner>/tap` to `brew`.

**Writing to the tap from a release.** The workflow's built-in
`GITHUB_TOKEN` can write only to its own repository, so publishing to a tap
needs a separate token with *Contents: read and write* on the tap
repository, stored as a secret such as `HOMEBREW_TAP_TOKEN`. GoReleaser's
documentation says the same: "you cannot use the default action token."

## One tap per organization, or one shared tap

**Agreed with the maintainer on 2026-12-17: a tap per organization**, for
now. Luma HUD's is `LumaWorkshop/homebrew-tap`; each organization in the
Luma family that ships a tool keeps its own. Every organization will ship
tools, so the question is real, not hypothetical.

| | A tap per organization | One shared tap, in one organization |
|---|---|---|
| The install command | Names the organization the tool lives in | Names one organization for every tool, including tools that live elsewhere |
| A leaked release token | Reaches that organization's tools only | Reaches every tool's recipe, since the token sits in every organization's secrets |
| Every tool at once | No single list in `brew`; a page would list them | One `brew tap` lists them all |
| A tool moving organization | Its recipe moves taps, with a `tap_migrations` entry; existing installs follow | Nothing changes |
| Repositories to keep | One per organization, each near-zero work since the release writes it | One |
| Tokens | One per organization, each limited to its own tap | One, copied into every organization |

Over time the shared tap is a little less confusing, especially when tools
move between organizations. The per-organization tap limits what one
leaked token can reach. A shared tap can close most of that gap with a
small GitHub App installed only on the tap repository, issuing short-lived
tokens to each release; that is more setup once, with no long-lived secret
to leak.

Neither choice is final: Homebrew moves a recipe between taps with
`tap_migrations`, and existing installs follow. On the roadmap's *To
revisit*: switch to one shared tap when tools move between organizations,
or people ask for every Luma tool in one place.

## What goes in the tap: formula or cask

A tap holds recipes of two kinds: **formulas** (`Formula/<name>.rb`) and
**casks** (`Casks/<name>.rb`). Homebrew supports both. What changed is
GoReleaser.

**GoReleaser has deprecated writing formulas for prebuilt binaries**:
softly since v2.10, as a deprecation since v2.16. Its deprecation notice:
"Historically, GoReleaser would generate _hackyish_ formulas that would
install the pre-compiled binaries. This was the only way to do it for
Linuxbrew at the time, but this is no longer true, and _Casks_ should be
used instead." It still works; it is listed under active notices, not
removed. Its replacement, `homebrew_casks`, exists since v2.10.

The install command is the same either way: `brew install
lumaworkshop/tap/luma-hud` finds a cask when there is no formula by that
name.

| Recipe | What it installs | Blocked on macOS? | `hud` | Upkeep |
|---|---|---|---|---|
| **Cask from GoReleaser** (`homebrew_casks`) | The prebuilt binary | Yes, unless handled: see below | No option for a second name | None: written each release |
| Prebuilt-binary formula from GoReleaser (`brews`) | The prebuilt binary | No: formulas are not marked | Possible | None for now; deprecated, so a switch comes one day |
| Formula that builds from source | Downloads the tagged source and builds it with Go | No | Easy: one `bin.install_symlink` line | The formula's URL and checksum change each release; a workflow step can update them |

## macOS and unsigned binaries

Homebrew marks a cask's files with `com.apple.quarantine`, as downloaded
from the internet. macOS then refuses to run an unsigned binary, saying it
"cannot be verified". Formulas are not marked, and neither is a file
downloaded by `curl`, so the one-line installer does not meet this.

GoReleaser's cask documentation: "Casks are supposed to be signed, even if
they are coming from a tap. … Not following this might lead to your app or
binary not running." It documents a hook that removes the mark after
install, and warns that "Apple may disable this bypass method in future
macOS versions without notice":

```yaml
homebrew_casks:
  - name: foo
    hooks:
      post:
        # replace foo with the actual binary name
        install_steps: |
          on_macos do
            run "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "{{ .StagedPath }}/foo"]
          end
```

The hook bodies use Homebrew's declarative install-steps language, not
arbitrary Ruby (GoReleaser v2.19 and later; the older `install:` keys are
deprecated).

| Option | What it means | For | Against |
|---|---|---|---|
| Remove the mark after install | The cask runs the hook above | Free; works today; no Apple account | Apple may stop allowing it; it skips a macOS safety check on purpose |
| Sign and notarize | Each release signed with an Apple Developer ID and checked by Apple | The proper fix; no warnings anywhere | An Apple Developer account (99 USD a year), signing secrets in CI, more setup |
| Tell people to remove it | A caveat printed after install, with the `xattr` command | No hook | A broken first run for everyone; rules out non-developers |

## What other projects do

**Well-known taps**, read on 2026-12-17:

| Project's tap | What is in it | macOS mark handled by |
|---|---|---|
| k9s | Prebuilt-binary formula, GoReleaser's older output | Not needed |
| HashiCorp | Prebuilt-binary formulas for command-line tools; casks only for desktop apps | Not needed |
| go-task | Moved from formula to cask in 2026 | The quarantine hook |
| GoReleaser | Casks | Signing and notarizing |
| Charm | Nothing current in its tap: its tools are in `homebrew-core` | Homebrew builds from source |

**Projects that have moved to casks.** A GitHub code search for
`homebrew_casks` in `.goreleaser.yaml` files, the first 100 results, of
which 99 could be read, on 2026-12-17:

| How the cask handles the macOS mark | Projects |
|---|---|
| The quarantine hook | 55 |
| Neither the hook nor notarizing | 39 |
| Notarizing, in GoReleaser's own `notarize` section | 5 |
| Both | 0 |

The sample is the search's first page, not the whole population, and
counts a project only by its `.goreleaser.yaml`. The 39 with neither may
sign elsewhere in their workflow, print a caveat, or not handle it at all;
the survey did not tell these apart.

**What this says.** Most existing taps still hold prebuilt-binary formulas,
GoReleaser's older default, and they keep working. Projects that have
moved to casks mostly remove the mark with the hook; few sign. A
source-built formula in a project's own tap is uncommon: that is
`homebrew-core`'s way, not a tap's.

## `hud`

ADR-0005 says the installer and the package formula create `hud` as a
symlink to `luma-hud`. A GoReleaser cask has no option for a second name:
`binaries` names the binary, and `alternative_names` is GoReleaser Pro only
and makes versioned casks such as `foo@1.2`, not aliases.

| Option | What it means |
|---|---|
| `luma-hud install` creates `hud` | One place does it for every front door: Homebrew, the installer and `go install`. Needs ADR-0005 edited, which names the formula. |
| A cask written by hand | Homebrew's cask language can install one binary under two names; GoReleaser's generator cannot. We would keep the cask instead of GoReleaser, every release. |
| No `hud` from Homebrew | Behavior differs by how Luma HUD was installed |

## Linux

GoReleaser's cask documentation covers macOS only and does not say casks
work on Linux. Formulas do. With a cask, Homebrew is the macOS front door
and Linux uses the one-line installer, unless a test shows casks work
there.

## Dead ends and corrections

- **"GoReleaser writes a formula."** True of its older output, which the
  release plan assumed. GoReleaser now writes casks, and the plan's
  "creates `hud`, as ADR-0005 plans" no longer comes for free.
- **A source-built formula as the recommendation.** Recommended briefly on
  2026-12-17 because it avoids the macOS mark and makes `hud` easy. Dropped
  as the lead once the survey showed it is uncommon in taps; it remains an
  option.

## Open

Homebrew moved to the roadmap's *After the MVP* on 2026-12-17; these wait
until then. Not yet decided by the maintainer:

1. The recipe: a GoReleaser cask, a prebuilt-binary formula, or a
   source-built formula. The latest lean is a cask with the quarantine
   hook, as go-task and most projects that have moved do, with signing on
   *To revisit* should Apple close the bypass.
2. How `hud` is created. Lean: `luma-hud install` creates it.
3. Linux through Homebrew. Lean: macOS only, tested once a cask exists.

Integrity beyond checksums is separate from Homebrew: build attestations
are agreed, and the rest is in [research-checksums.md](research-checksums.md).

Once these are settled, the maintainer creates `LumaWorkshop/homebrew-tap`
and the `HOMEBREW_TAP_TOKEN` secret.

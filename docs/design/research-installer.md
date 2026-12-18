# One-line installer research

How the one-line installer works: where it is served from, what it does,
and the choices behind it. Gathered from 2026-12-17. **Draft.** What is
agreed is marked so; the rest is open. Dead ends are recorded on purpose.

The installer is the front door for anyone who is not a Go developer, in
[release-plan.md](release-plan.md), *How people install Luma HUD*. It
stands on the release binaries, which GoReleaser builds and attests on
every version tag ([research-checksums.md](research-checksums.md)).

## Already settled elsewhere

| Part | Settled by | So the installer |
|---|---|---|
| Runs `luma-hud install` at the end | The release plan: "one step, end to end" | Sets Claude Code's status line itself |
| Puts the binary in `~/.local/bin/` | [where-configuration-lives.md](../policy/where-configuration-lives.md): executables go in `~/.local/bin/`, flat, so they are on `PATH` | Installs `~/.local/bin/luma-hud`, and says how to add the folder to `PATH` when it is missing |
| Creates `hud` beside it, unless one exists | ADR-0005: the installer creates the symlink; on a collision the person skips it | Skips `hud` when another is already on `PATH`, and says so |
| Checks the checksum | [research-checksums.md](research-checksums.md), *A guide for other projects* | Refuses a file that does not match `checksums.txt` |
| Kept in this repository, short and readable | [research-checksums.md](research-checksums.md), T18 | Is `install.sh`, plain POSIX `sh` |

A run, as proposed:

```
$ curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh | sh
Installed luma-hud v0.1.3
  in ~/.local/bin/luma-hud
  checked against checksums.txt
  hud links to it
Luma HUD is Claude Code's status line
  in ~/.claude/settings.json
  runs $HOME/.local/bin/luma-hud render
```

## Where the script is served from

**Agreed with the maintainer on 2026-12-17: attached to each release, with
no domain for now.** The line people paste:

```sh
curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh | sh
```

| Option | For | Against |
|---|---|---|
| **Attached to each release** (agreed) | Each version's script is fixed to its release and attested with the binaries; `latest` fetches the script that shipped with the binaries it installs | A fix to the script alone needs a release |
| From the main branch, `raw.githubusercontent.com/…/main/install.sh` | Common; a fix is live on push | Serves whatever `main` holds now: any push changes what everyone runs (T18) |
| A short address of our own | Short and memorable | A domain and hosting to keep, and one more thing that can be taken over |

### What other projects do

The `curl … | sh` line in the README of 24 popular tools, read on
2026-12-17; 12 have one:

| Served from | Tools | Count |
|---|---|---|
| An address of their own | uv, Deno, Bun, Starship, Ollama, mise, Atuin, just, k3s | 9 |
| GitHub, the main branch | zoxide | 1 |
| GitHub, a fixed version tag, changed in the README each release | nvm | 1 |
| GitHub, attached to each release, linked directly | none of these | 0 |

Behind some of the addresses is a fixed, versioned script:
`astral.sh/uv/install.sh` redirects to
`releases.astral.sh/installers/uv/latest/uv-installer.sh`, the installer
shipped with the latest release, and `deno.land/install.sh` redirects to a
versioned `install@v0.3.3`. The pattern the large tools reached is **a
short address of their own in front of a per-release script**. Projects
without an address mostly serve from `main`.

Luma HUD takes the per-release script now; a short address can point at it
later, and the line people already pasted keeps working. On the roadmap's
*To revisit*.

## Checking what it downloads

**Agreed with the maintainer on 2026-12-17: checksum only, for now.** The
script refuses an archive that does not match `checksums.txt`. Attestation
checks wait for real users; each can be added later without touching
anyone's installed copy.

What each guards, from [research-checksums.md](research-checksums.md)'s
catalogue:

| | A broken download | Everything on the release swapped (T14, T15) | Only the archives swapped (T14) |
|---|---|---|---|
| **Checksum in the script** (agreed) | ✅ | ❌ the checksums are swapped too | ❌ |
| A careful path in `setup.md`: download `install.sh`, `gh attestation verify` it, then run it | ✅ | ✅ a swapped script has no attestation | ✅ |
| `gh attestation verify` inside the script, when `gh` is present | ✅ | ❌ a swapped script skips its own check | ✅ |
| Requiring `gh` | ✅ | ❌ as above | ✅ |

**A check inside the script is partly circular.** The script ships on the
same release as the archives, so whoever can swap the archives can swap
the script and delete the check. Only a check made *before* running the
script proves anything, which is the careful path.

**Write access defeats every installer check.** Anyone who can change a
release can also push a commit and tag and let the real workflow build it,
attested. What still helps is making that path the only one, and a public
one: attestations force an attack through commits, tags and workflow runs
that everyone can see, keep old versions clean, and make recovery a matter
of revoking a token and releasing again. The real defenses are outside the
installer: two-factor authentication, few and narrow tokens, and care with
what runs on a machine holding a `gh` login.

| Way to gain write access | Limited by |
|---|---|
| The `gh` login stored on a maintainer's machine, read by malware; the 2025 "Shai-Hulud" npm worm stole developers' GitHub tokens this way | Care with what is installed; trusting only tools and agents that can use `gh` |
| A personal access token, leaked in a file, log or screenshot | Few tokens, fine-grained, one repository each, with an expiry |
| The GitHub account itself | Two-factor authentication, ideally a passkey or security key |
| Another person with write access | Few people, each with the least role they need |
| An installed GitHub App or OAuth app | Reviewing installed apps, removing unused ones |
| The release workflow's token | Short-lived, only on tag pushes; actions pinned by commit; never given to pull requests from forks |

Every piece can be added later without disrupting anyone: attesting
`install.sh` is one line in the attest step, the careful path is
documentation, and an in-script check reaches people the next time they
paste the line, as long as it skips rather than fails when `gh` is
missing or signed out. None of it reaches back to releases already
published. On the roadmap's *To revisit*.

## Picking a version, and updating

**Agreed with the maintainer on 2026-12-17.**

- **Updating is pasting the same line again.** It installs the latest
  release over the old one; `luma-hud install` then finds the status line
  already pointing at it and changes nothing. No `hud update` yet: a
  command that replaces itself is its own risk (T24), worth taking only
  once people ask for it.
- **`LUMA_HUD_VERSION` picks a version**, for going back after a bad
  release or for testing. Unset, the installer takes the latest. It
  follows ADR-0008's environment layer.

```
$ curl -fsSL …/install.sh | LUMA_HUD_VERSION=v0.1.2 sh
Installed luma-hud v0.1.2
  in ~/.local/bin/luma-hud
  replaced v0.1.3
  checked against checksums.txt
```

| Option | What people type | Used by | Why not |
|---|---|---|---|
| **An environment variable** (agreed) | `curl -fsSL …/install.sh \| LUMA_HUD_VERSION=v0.1.2 sh` | uv, Bun, Deno, for their own settings | |
| A flag passed through `sh` | `curl -fsSL …/install.sh \| sh -s -- --version v0.1.2` | rustup, Starship | `sh -s --` puzzles most people |
| A versioned URL only | `…/releases/download/v0.1.2/install.sh` | | The script cannot tell which URL it came from, so each copy would need its version stamped in at release time |

## Built

`install.sh`, 2026-12-17, checked by shellcheck in `scripts/check`, and
attached to each release by GoReleaser. Tried on macOS against a release
built by a GoReleaser dry run, in a temporary home folder:

| Case | Result |
|---|---|
| First install, `~/.local/bin` not on `PATH` | Installed, `hud` linked, the `PATH` line shown, status line set |
| The same again | Installed, with nothing more to say |
| Replacing an older version | `replaced v0.1.1` |
| A version that does not exist | Refused, naming the address and curl's reason |
| An archive one byte off | Refused, with both checksums |
| A link where `luma-hud` goes | Refused: likely someone's own build |
| Another `hud` already on `PATH` | Installed; `hud` skipped, naming the other |
| Another status line already set | Installed; `luma-hud install` refuses and shows `--replace` |
| `latest`, from GitHub | Resolved the newest tag |

## Checked on every release

`.github/workflows/release-check.yml` installs each release with the
published line on every platform; see [research-ci.md](research-ci.md).

## Open

- **Tried with v0.1.3, the first real release:** the release carried the
  four archives, `checksums.txt` and `install.sh`; the line above
  installed v0.1.3 from GitHub into a temporary home folder on macOS; an
  archive's attestation verified, naming `release.yml` at the tag and
  its commit, and a copy one byte off failed.
- **Linux, tried with v0.1.3** in fresh containers, the line above as
  written, each then rendering a status line:

  | System | `sh` | arm64 | amd64 |
  |---|---|---|---|
  | Debian 12 | dash | ✅ | ✅, emulated |
  | Alpine 3.20 | busybox | ✅ | ✅, emulated |

- **Not yet tried:** a shell under Rosetta on Apple silicon, which should
  take the arm64 build. It needs a Mac with Rosetta installed.

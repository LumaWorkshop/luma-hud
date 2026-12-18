---
type: decision
title: Configuration lives in .luma/config and under ~/.config/luma/luma-hud, following XDG
decided: 2026-12-17
stage: draft
reopen_trigger: Luma HUD gains a long-lived process that must watch rather than re-read, or a platform where XDG paths cannot be honoured without a mapping this record does not give.
---

# ADR-0008: Configuration lives in `.luma/config` and under `~/.config/luma/luma-hud`, following XDG

## Summary

Two homes and one rule of thumb. What a project declares is committed in
`.luma/config/luma-hud.toml`. What belongs to a person on a machine lives
under `~/.config/luma/luma-hud/` and is not committed. Data, state and cache
follow the XDG Base Directory Specification under the same `luma/luma-hud`
nesting. Settings resolve through one function, lowest layer to highest, and
are re-read on every run. Three documents copied into
[docs/policy](../policy/) carry the detail.

## Problem

Luma HUD will have settings (when each segment shows, its conditions, the
separator), caches (Git results per session), state (the view each session
has loaded, logs) and, possibly, a project's own suggestions about
how its sessions should be displayed. Each needs a home, and the wrong home
has a specific failure: a decision stored under a cache path is silently
reverted when someone clears caches; a personal setting committed to a
project is somebody's private business published; a project file that is not
committed means two people on the same commit see different rules.

Every tool on a machine also has to agree where things go, or a single rule
about all of them cannot be written. The Luma family has settled this once,
for every tool; adopting it here means copying the settlement in.

## Decision

- **Three documents are adopted and vendored** under [docs/policy](../policy/):

  | Document | Kind | What it settles |
  | --- | --- | --- |
  | [where-configuration-lives](../policy/where-configuration-lives.md) | policy | The two homes, the XDG tiers, nesting under the organization, the test that tells configuration from cache, and that secrets are referenced, never held |
  | [configuration-precedence](../policy/configuration-precedence.md) | background | Six layers, lowest to highest; why the committed file appears twice as `[defaults]` and `[require]`; flags never persist; read per invocation |
  | [add-a-setting](../policy/add-a-setting.md) | procedure | Four questions that decide where a new value lives and how strongly it binds |

  The copies are the binding text, adjusted only in link form, in example
  paths changed to Luma HUD's, and in a note at the top of each.

- **Luma HUD's paths:**

  | Path | Holds |
  | --- | --- |
  | `.luma/config/luma-hud.toml` | What a project declares, committed: `[defaults]` it suggests, `[require]` it mandates, and its `id`. Optional; Luma HUD never creates `.luma/` in someone's project on its own. |
  | `~/.config/luma/luma-hud/config.toml` | A person's settings for every project |
  | `~/.config/luma/luma-hud/projects/<id>.toml` | A person's settings for one project, keyed by the committed `id` |
  | `~/.local/state/luma/luma-hud/` | Logs, and per-session state such as the view loaded and changes made for one session: deleting it loses a decision someone made, so it is not cache |
  | `~/.cache/luma/luma-hud/` | Derived and regenerable: Git results per session, cached guides |
  | `~/.local/share/luma/luma-hud/` | Anything Luma HUD installs and manages, such as a skill it provides |

  `<application>` is never truncated: `luma/luma-hud`, never `luma/hud`.

- **Files in the state directory.** What `render` writes is kept one
  concern per file, so a writer touches only its own file and needs no
  locking: `render` runs in every session at once. What only hand-run
  commands write shares one file, `state.json`, since a person runs one
  command at a time. Added 2026-12-17; `state.json` and `log/` reworked
  for `hud debug` ([research-cli.md](../design/research-cli.md),
  *Debugging*).

  | File | Holds | Written by |
  | --- | --- | --- |
  | `state.json` | What commands must remember: under `install`, the status lines it replaced, for `uninstall` to restore; under `debug`, when debug mode ends (`until`, in UTC, or none). Written whole to a temporary file, then renamed. | `install`, `uninstall`, `hud debug` |
  | `last-failure` | The last time the status line could not be drawn, and why, for `doctor` | `render` |
  | `log/<session-id>.jsonl` | Each session's log, one JSON object per line with a `level`; debug mode adds a `debug` line per update. Rotates at 10 MB to `<session-id>.1.jsonl` and on; the oldest files are removed once the folder passes 100 MB, a setting from v0.3. | `render` |
  | `sessions/<id>.json` | Per-session state: the view loaded for the session, changes made for it alone, and `render`'s last update and width, which `print` replays; removed when stale (R12) | The settings and view commands, and `render` |

  `install.json`, the first form of `install`'s state, is read once and
  folded into `state.json`. One state file for everything was weighed and
  set aside: `render`'s writes from every session would need locking, would
  rewrite everything on every update, and a corrupt write would lose
  everything at once.
  The committed file is `luma-hud.toml` and not a shortened name, because
  ADR-0005 says nothing in this tool is called `hud`.

- **Precedence**, lowest to highest: built-in defaults; `config.toml`;
  the project's `[defaults]`; `projects/<id>.toml`; the project's
  `[require]`; environment variables and flags for this invocation only.
  One resolution function, from the first release, even while only one layer
  exists.

- **Read on every run.** The renderer is short-lived (ADR-0002) and pays
  nothing to re-read, which is what makes "change it and the next update
  shows it" true.

- **XDG environment variables are honoured** (`XDG_CONFIG_HOME` and its
  siblings) on every platform. Windows defaults for when they are unset are
  decided when Windows is built, and recorded.

- **Vendor configuration is written by Luma HUD, never by hand.** The
  `statusLine` entry in the harness's settings is written by the installer
  and the change is printed for the person to see.

## Why

- **The test "if deleting it loses a decision somebody made, it is not
  cache"** resolves almost every placement and prevents the nastiest failure,
  a cache clear that silently changes behaviour.
- **Nesting under the organization** lets one rule cover every Luma tool on a
  machine, with no wildcard and nothing to widen when another tool arrives.
- **The committed file read twice** lets a project both suggest and mandate
  without a rule a reader has to remember: the precedence is in the file.
- **Keying personal project settings by a committed identifier** survives
  moves, second clones and repositories without a remote, which a path or a
  URL does not.
- **Re-reading per run** costs a short-lived process nothing and keeps
  settings honest; the policy's own argument against memoising applies with
  full force to a renderer that runs hundreds of times a session.

## Alternatives

- **A single `~/.claude/luma-hud.json`**, as several status-line tools do.
  Rejected: it ties Luma HUD's settings to one harness (R32) and gives the
  family's rules nothing to match.
- **A gitignored `luma-hud.local.toml` beside the committed file.** More
  ergonomic, and rejected for the policy's reason: an uncommitted file
  inside `.luma/` breaks the promise the directory makes.
- **Flat `~/.config/luma-hud/`.** Rejected: one deny rule per tool, or a
  wildcard that holds only while every tool is named `luma-*`.

## Tradeoffs

**Cons**
- Up to four files read per update. Small TOML files, and within the render
  budget, but it is work a minimal script does not do.
- A project-level file for a status line may rarely be wanted. It costs
  nothing when absent.
- Three documents to keep in step with the family's versions by hand.

## Follow-up

- Phase 0 writes the resolution function and the paths; phase 4 adds the
  settings themselves.
- Decide Windows defaults for unset XDG variables when Windows is built.

## Revisit When

Luma HUD gains a long-lived process that must watch rather than re-read, or a
platform where XDG paths cannot be honoured without a mapping this record
does not give.

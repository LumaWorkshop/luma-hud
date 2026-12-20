# For maintainers

How to run Luma HUD from your clone, check a change, and work on the project.
To install a released version instead, see [setup.md](setup.md).

## Run your clone's build, once

```sh
scripts/dev-install
```

This builds your working folder into `bin/luma-hud`, which Git ignores, and
puts three links: in Go's bin folder, `luma-hud` to that build and `hud` to
`luma-hud`; and in Claude Code's skills folder, `~/.claude/skills/hud` to
your clone's `skills/hud`. It refuses to replace a real file or folder
there, so a released version installed with `go install`, or a skill
`luma-hud install` wrote, must be moved aside first.

**From then on there is nothing to reinstall.** `scripts/check` rebuilds
`bin/luma-hud` at its end, and only when every check has passed, so the
installed command, and Claude Code's status line, follow your working tree
and never run a change that failed. The skill is your working tree's own,
so an edit to `skills/hud/` reaches your next conversation with Claude.

Point Claude Code at it as a user would: `luma-hud install`, or the entry it
prints, in a dotfiles manager's source if one owns your settings. See
[setup.md](setup.md), step 3. Install sees the linked skill and leaves it
as it is, and adds the rule that lets Claude run `luma-hud` without asking.

To go back to a released version, delete the three links and follow
[setup.md](setup.md).

## Check a change

```sh
scripts/check
```

Everything that must pass before a change lands: the build, `go vet`, the
tests, `golangci-lint` and `gofmt`; then the refresh of `bin/luma-hud`.
Install the linter once, at the version the script names:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
```

The script finds it on your `PATH` or in Go's bin folder. It also warns
when a design is ahead of its code ([the pipeline](design/pipeline.md)),
and checks the hud skill: every command and flag it names exists, its
examples run, and `vocabulary.md` matches the glossary.

## Try the skill with Claude Code

```sh
scripts/skill-test          # the critical paths
scripts/skill-test --all     # every scenario, the long test
```

It runs the hud skill through Claude Code, each conversation in a
throwaway project with its own settings, and checks what each one changed;
the transcripts are kept for reading. It uses your own Claude Code login,
so it runs only when the maintainer approves: recommended before every
release, never from `scripts/check` or CI.

## Before every commit

- **Commits are authored as Luma Founder.** This clone's Git configuration
  sets it; check with `git config user.name` before the first commit in a
  new clone.
- **Run the privacy check** on what is staged, on its own, and read what it
  prints, as [CLAUDE.md](../CLAUDE.md) describes. Nothing about the
  maintainer, their machines or their setup is ever committed.

## Releasing

0. Recommend running `scripts/skill-test` first; run it once the
   maintainer approves.
1. Commit, then tag the commit: `git tag -a v0.1.3 -m "v0.1.3: what it adds"`.
2. Push the commit and the tag: `git push origin main v0.1.3`.
3. Write the release notes: `gh release create v0.1.3 --verify-tag`. If
   the workflow created the release first, add them with
   `gh release edit v0.1.3 --notes-file notes.md` instead.

Pushing the tag runs `.github/workflows/release.yml`, and nothing else does.
GoReleaser builds macOS and Linux binaries for Apple silicon and Intel, from
`.goreleaser.yaml`, and attaches them with `checksums.txt` to the release,
keeping the notes written by hand. Each archive is then attested; check one
with `gh attestation verify <archive> --repo LumaWorkshop/luma-hud`. `--version` comes from the tag, so the
tagged commit must be the one pushed.

## Working on the project

- What is next: the [roadmap](design/mvp-roadmap.md), *Where we are*, and
  the [release plan](design/release-plan.md).
- Decisions are recorded in [docs/decisions](decisions/README.md); terms in
  the [glossary](glossary.md); every segment group and preset is mocked up
  before it is built, in [segment-groups](design/segment-groups/) and
  [presets](design/presets/) (ADR-0020).
- When `scripts/check` warns that a design is ahead of its code, follow
  [the pipeline](design/pipeline.md).
- [CLAUDE.md](../CLAUDE.md) holds the rules agents follow here, the privacy
  rule included, which applies to people too.

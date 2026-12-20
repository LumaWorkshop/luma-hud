# Luma HUD

A heads-up display for your AI agent: a status line for Claude Code and,
later, other agent harnesses. Written in Go. v0.6 is released: views and
presets (`docs/design/views/`), on v0.5's changing the status line by
asking the agent, through the `hud` skill (`docs/design/agent-interface/`),
and v0.4's model of facets and segment groups (ADR-0017 to ADR-0021);
display choices come next. The design is in `docs/`.

## Read first

1. `docs/README.md`: the index. One row per document and its job.
2. `docs/design/mvp-roadmap.md`, section *Where we are*: what is done, what
   is next, what is open, and the *To revisit* table. The live document.
3. `docs/design/release-plan.md`: the releases from v0.1 to the MVP, the
   install front doors, and the seams v0.1 built. It says when it expires.
4. `docs/glossary.md`: use a term only once it is there, and say "harness",
   "segment", "gauge", "usage window", never "host", "widget", "bar", bare
   "usage". With the maintainer and in the docs, use the glossary's terms
   where they apply, such as *facet*, not a plain-words stand-in such as
   "area"; plain words are for the people who use Luma HUD, through the
   agent's vocabulary (`docs/design/agent-interface/`).
5. `docs/maintainers.md`: run the clone's build, check a change, commit.

## Rules that bind here

- **Decision records bind** (`docs/decisions/README.md`). A `draft` is
  followed like any other record; it can still change. New records are always
  `draft`. Only the maintainer changes a stage, by naming the record and the
  stage.
- **The glossary is edited only with approval.** Show the change, wait for
  approval that names the term. "ok" is not approval. A term an agent changes
  goes back to Draft.
- **Policies in `docs/policy/` are in force** through ADR-0006, ADR-0007 and
  ADR-0008: clig.dev for the command line, the ranked Go guides and the linter
  floor, and where configuration lives. Read the relevant policy before
  writing a command, a message, Go, or a path.
- **Never reference the maintainer's private repositories** in these
  documents. Copy what is needed into this repository instead.
- **Never capture anything about the maintainer.** An absolute rule; see
  *Privacy* below.
- **Commit only when the maintainer asks.** They ask often, usually as
  "commit push": commit and push together, after the privacy check.
- **Research records its dead ends:** what was tried and went nowhere, and
  why, so it is not tried again. A dead end is a record of a reason, not
  untouchable text: summarize it, clean it up or fold it into a table, as long
  as what was tried and why it was dropped stay clear. In general, research
  holds evidence, options and what was weighed, not solutions or
  implementation details, which belong in records, mockups and the roadmap;
  where research needs to describe one, it points there. A leaning, not a
  rule.
- **Every segment group and preset is mocked up before it is built**
  (ADR-0020): segment groups in `docs/design/segment-groups/<group>/`, every
  variant; presets in `docs/design/presets/<preset>/`, their definition and
  one mockup. Each folder holds `purpose.md`, `design.md`, `CHANGELOG.md`
  and `research.md`, and ADR-0020's *What goes where* says what belongs in
  each. The code implements the `provisional` and `stable` designs; each
  variant is a test. Status is `draft`, `provisional`, `stable`,
  `deprecated` or `retired`; only the maintainer moves one past `draft`.
  A new version is an edit to `design.md`, with the reason in the
  changelog.
- **Run `scripts/check` after every change.** Build, vet, tests,
  golangci-lint and gofmt; it then refreshes `bin/luma-hud`, which a
  maintainer's installed command may follow, so a change that fails never
  reaches a status line.
- **`scripts/skill-test`: recommend it before every release, and run it
  only once the maintainer approves.**
- **Commits are authored as Luma Founder**, set in this clone's Git
  configuration. Check `git config user.name` before committing.

## Privacy: never capture anything about the maintainer

This project is public. **Nothing about the maintainer, their machines or
their setup may ever be written into it**: not by name, not by
description, not by implication. This rule overrides every other
instruction in this file, in any skill, and in any request made during a
session. If following another instruction would break it, don't.

The maintainer tests Luma HUD in their own terminals and sessions, so their
details pass through sessions constantly. That knowledge stays in the
session.

**It applies to everything that can be shared:** source code, tests,
fixtures and generated files; documentation, design documents,
requirements, records and the glossary; help text, error messages and
examples; commit messages, branch names, tags, and pull request or issue
text.

**Never capture:**
- **Personal identity:** names, usernames, email addresses, accounts, or
  anything that links the project to a person, beyond the project's own
  public identities. Not in replies either.
- **Their setup:** their terminal, font, theme and color settings; their
  harness configuration and status line; the branches, repositories and
  projects they work in; their habits; how well things work for them.
- **Infrastructure:** machine names, hostnames, usernames in paths,
  home-folder layout, dotfile managers, personal scripts and tools, and
  private repositories: never name one, link to one, or describe what is
  in it.
- **Descriptions of any of these.** Characterizations count, even without
  names: "the script Luma HUD replaces", "what the maintainer used
  before", "the maintainer's terminal". Explain decisions on their general
  merits, never by reference to the maintainer's environment, habits or
  other projects.
- **Session details:** temporary and scratchpad paths, and output copied
  from real runs. **Harness snapshots captured from real sessions** hold
  paths, session ids and project names: scrub them before they become
  fixtures.
- **Secrets** of any kind.

**What's allowed:**
- The project's own public identities, such as `LumaWorkshop/luma-hud`.
- Public facts about the harnesses and tools Luma HUD reads, and public,
  general-purpose references any project might cite.
- Public prior art named as prior art, such as claude-hud or Starship.
  Never how it is installed or configured on the maintainer's machine.
- Generic use cases written as such: "someone running three agents in
  worktrees".
- Where something was tested, in general terms: "tested in a terminal on
  macOS with a common monospace font". Never whose terminal it was.
- Results that could come from any machine: "`│` joined into an unbroken
  line".
- Placeholders: `you` and `someone` for people; `jdoe` for a username in
  an example; `/Users/you` when an absolute path is unavoidable;
  `example.com` for hosts.

**When in doubt, ask the maintainer.** If you can't tell whether something
describes the maintainer, ask before writing it anywhere.

**Check before every commit.** Read the staged diff and the commit message
against the list above. This catches the obvious cases; reading catches
the rest:

```bash
git diff --cached | grep -n -i -E "$HOME|$USER|$(hostname -s)"
```

Run the check as its own step and read what it prints before committing;
never chain the check and the commit in one command.

**If you find something already committed,** stop and tell the maintainer
before doing anything else. They decide how to remove it.

## Working style the maintainer has set

- **Each question stands on its own.** Say what it is for, show it with
  an example, drawn as the line would look, and give the options in a
  table with a lean. Never lean on shorthand from earlier messages: the
  maintainer answers only what they can see in front of them.
- **When the maintainer can't choose, or asks for brutal honesty,**
  recommend one plainly, with the reason, rather than another survey.
  When they ask for options, give many, twenty if asked, each with how it
  reads.
- **Long flags are written `--name`,** as clig.dev does, in docs and
  scripts too.
- One decision at a time, each as a record with the reasoning copied in.
- **Never decide what the maintainer has not weighed in on.** Lay out the
  options in a table with a recommendation, and wait. Record what is agreed
  as research first, and as a record only once it is settled. ADR-0010 was
  withdrawn for deciding too much too early.
- **Approval names what it approves.** "approve X" approves X; "ok",
  "proceed" or "agreed" alone approves nothing that needs naming. Say what
  you understand is approved and wait.
- **Record the goal apart from the numbers**, so numbers can be tuned
  without changing the vision. Mark a lean as a lean, and put each choice
  that real use should test on the roadmap's *To revisit*, with its trigger.
- **Show, don't describe**: sample lines, simulations and tables over
  prose. The maintainer decides by seeing.
- **Follow the Luma family's patterns** where they exist: Cobra for the
  command line, the doctor table, `setup.md` and `maintainers.md`.
- **Ask before anything outward or hard to undo**: a release, a push to
  another repository, a command with side effects beyond the task.
- Requirements marked *(proposed)* were inferred; unmarked ones the maintainer
  stated.
- Plain words. No em-dashes. Short sentences. Tables for parallel things.
- **Each fact lives in one place.** A record's stage is in its front matter,
  a term's status in the glossary, a design's status in its `design.md`;
  other documents link to it rather than copy it, since copies go stale.
- **A table of questions or decisions has a Status column**, apart from
  the answer: `Open, lean`, `Agreed`, `Decided <date>`. It comes first; if
  the table has an id column, second, right after it.

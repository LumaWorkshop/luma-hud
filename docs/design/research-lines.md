# Lines research

One line or several: when the composite is one line, when it is more, and
how a person moves between the two. This document gathers what is decided,
the evidence so far, and the questions still open, so the full view is
built against evidence rather than made up early. **Draft, awaiting the
maintainer's review.** Nothing here binds until a decision record adopts
it.

Terms are the [glossary](../glossary.md)'s. What goes in a segment is
[research-segment.md](research-segment.md); which segments the composite
carries is [research-hud.md](research-hud.md).

## What is decided

| Source | Says |
|---|---|
| [ADR-0003](../decisions/archived/ADR-0003-one-line-by-default.md), draft | Reworded to match *Agreed so far* below. Before that: one line by default, never wrapping, shortened by priority order when narrow. A full view a person summons and dismisses. |
| R1 | One line by default. |
| R22 | A person can expand the HUD to more lines and collapse it back to one; each change shows within the next update. |
| R34 *(proposed)* | A person can switch between views that show different things, such as cost or agents. |
| R35 *(proposed)*, Later | The full view may close on its own after a period. Whether this is wanted is open. |

ADR-0003 leaves open how the full view is summoned, whether it has
several views, and whether it closes on its own.

## Agreed so far

Agreed in conversation on 2026-12-17. To be confirmed by record. *View*,
*slim view*, *full view* and *default view* entered the glossary,
and R1 was reworded to match.

- **Views come in two kinds: slim and full.** The HUD shows a slim view or
  a full view; no "mode" term is needed.
- **A slim view is one line, two at most.** One is preferred: every
  line it takes is paid for all session. R1 and ADR-0003 were reworded
  to match.
- **Full views are several lines about one concern**, summoned and
  dismissed, and a person tabs between them.
- **The default is a pointer**, like a symlink: one setting names the
  slim view shown normally, another the full view that opens
  first.

  ```toml
  slim.default = "core"
  full.default  = "overview"
  ```

- **Views are shipped, not user-defined**, like color schemes.
- **View names are namespaced by kind**: `slim.core`,
  `full.git`. A slim and a full view may share a short name,
  such as a future `slim.git` beside `full.git`. Commands and
  settings take full names only, so a name never becomes ambiguous when a
  view is added; shell completion carries the typing.
- **`default` is a reserved name in each namespace**, an alias like a
  symlink: `slim.default` points at `slim.core`, and
  `full.default` at `full.overview`.

**Shipped in the MVP:**

| Kind | View | Shows |
|---|---|---|
| Slim | `slim.core` | The default. The winner of phase 2's candidate lines. |
| Slim | `slim.minimal` | Model and context used, for narrow terminals; the five-hour window only when over pace ([mockup](views/slim.minimal/mockup.md)). Proves more than one slim view works. |
| Full | `full.overview` | The default. The session at a glance, before tabbing on. |
| Full | `full.git` | What matters about the repository: how much is uncommitted, how far ahead or behind. |
| Full | `full.context` | What is loaded into context, how many skills, what is using it. |

**Candidates after the MVP:** a `cost` full view and an `agents`
full view. The maintainer likes both; neither ships in the MVP.

Full views tab in the order `full.overview`, `full.git`, `full.context`. Phase 2
already builds candidate lines A, B and C as settings, which are slim
views, so supporting several costs nothing extra.

**Still open:** what earns a slim view its second line: a person
turning it on, or only when the line would otherwise drop segments.

## Evidence so far

Gathered from ADR-0003 and [prior-art.md](prior-art.md). Not yet checked
again for this document.

- **The harness's documentation warns** that multi-line output with escape
  codes is more prone to glitches.
- **claude-hud renders two lines by default**, and adds lines for tools,
  agents and todos. Its second line is mostly usage windows, which API-key
  accounts do not have.
- **claude-powerline wraps when narrow**, so its line count is not
  predictable.
- **No surveyed tool has a view a person opens and closes.** Tools that show
  several lines show them always.
- **Every line the composite takes is a line the conversation does not
  have**, on every update, all session.

## Open questions

1. **Does Claude Code render several lines reliably?** Which terminals
   glitch, and is it the escape codes, the line count, or a change in line
   count between updates that causes it?
2. **What does a change in height cost?** When the composite grows from one
   line to four, does the conversation above it jump? Is that worse than a
   fixed height?
3. **How is the full view summoned?** A companion command that records
   the choice per session in the state directory (ADR-0008), read on the
   next update, is the obvious shape. Others: a hook, a key binding the
   harness offers, a file the person touches.
4. **How is it dismissed?** The same command, a timeout (R35), or the end
   of the session.
5. **What goes in it?** The segments that did not fit the line, more
   segment parts of the same segments, different segments altogether, or a
   view chosen by name (R34).
6. **How is a multi-line composite shaped?** *Partly answered in
   [research-segment.md](research-segment.md): a view's layout is a list of
   groups; how a full view breaks lines and aligns is layout, decided per
   view, and never the separator.* First asked: One segment per line, rows of
   segments each joined by the separator, or a label and value per line.
   Segments know nothing of other segments, so the shape belongs to the
   renderer.
7. **How many lines at most?** A cap keeps the full view from taking
   over the terminal.
8. **What do other harnesses allow?** One line only, several, or none.
   Matters for R32: a design that needs several lines must say what it
   does where there is one.

## Idea: switch a view, or print it as a report

*Superseded by [research-cli.md](research-cli.md): views
are switched with `hud full` and `hud slim`, and printed with `hud print`.
Kept as the record of how the idea began.*

Raised by the maintainer on 2026-12-17. Open.

A companion command could do either of two things with a view such as
`cost`:

| | Switch | Report |
|---|---|---|
| Does | Changes which view the HUD shows; the next update renders it | Prints the view once to standard output, now |
| Shape, roughly | `hud view use full.cost` | `hud view print full.cost` |
| Lasts | Until tabbed or dismissed | It is output: scrollback, a pipe, a file |
| Good for | A glance while working | A fuller look; run inside Claude Code as `! hud view print full.cost`, it lands in the conversation, where the agent can read it too |

What the report costs that the switch does not:

1. **Data.** A command typed in the shell gets no harness snapshot. The
   renderer would keep the last normalized snapshot per session, a small
   file in the state directory, for the report to read. That is new state,
   to weigh against R12 and ADR-0004. Collected values could be gathered
   fresh.
2. **Which session.** With several open, the report picks one: the most
   recent in this project, or one named by a flag.
3. **The glossary.** *Companion command* says companion commands never
   print a composite. A report needs that loosened, or the report defined
   as something other than a composite.

**Command names.** The maintainer rejected `view` and `show` as verbs:
ambiguous, since "show" could mean in the HUD or here. The
[command-line style guide](../policy/command-line-style-guide.md) shapes
commands as a noun then verbs, as `gh pr list` does, so *view* is the noun:

```
hud view use full.cost      the HUD shows the cost view, from the next update
hud view print full.cost    prints the cost view here, once, and exits
hud view list                   the views, their kind, and which are defaults
```

| Job | Verb | Clear? |
|---|---|---|
| Switch | **use** | Yes: make it active. As `nvm use`, `kubectl config use-context`. |
| Switch | switch | Yes, as `git switch`. |
| Switch | select, set | Weaker: "set" reads as a lasting setting. |
| Switch | open | No: a file, a browser? |
| Report | **print** | Yes: standard output, nothing else. |
| Report | report | Weaker: sounds like writing a file. |
| Report | render, show | No: render is the renderer's job; show is ambiguous. |

Leaning *use* and *print*. Open: whether `use` lasts for the session or
until changed, and the verbs for tabbing and dismissing, such as
`hud view next` and `hud view close`.

## What to test

To be filled once the questions above are narrowed: printing one-line and
multi-line composites into Claude Code in real terminals, with
and without escape codes, and switching between them across updates.

## Dead ends

- **Collapsed and expanded**, the first names for the two kinds of view,
  renamed *slim* and *full* on 2026-12-17: shorter, and namespaced names
  read better (`slim.core`, `full.git`). Also weighed: folded, closed and
  open, glance, brief, docked, tucked, short, mini. **Compact** was the
  closest rival and was rejected because it collides with Claude Code's
  `/compact` and the glossary's *Compaction*.
- **Default set**, the glossary's term for the segments on with no
  configuration, retired on 2026-12-17. Views replaced it: what it meant
  is now the segments in `slim.core`.

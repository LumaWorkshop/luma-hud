# Glossary

The words maintainers use for Luma HUD's concepts. Everyday words people say are
mapped onto these later. Use a term in a design, plan or conversation only once
it's in here.

The plain words the agent says to people for each term are in the skill's
[vocabulary.md](../skills/hud/vocabulary.md); a test keeps the two in step.

**Agents must not edit this glossary** unless they have first (1) shown the proposed changes and (2) received explicit approval for them. **Approval names what it approves:** "yes, approve segment" is approval; "yes", "sure" or "ok" alone is not. When the reply doesn't name it, the agent says what it understands is being approved and waits for that to be confirmed. A status changes only when the maintainer names the term and its new status. **A term an agent changes goes back to Draft,** whatever its status was, so it gets reviewed again, unless the maintainer's approval says to keep its status.

Status: **Draft** = proposed, awaiting the maintainer's review. **Provisional** =
in use, but not yet settled: it may still change, and changing it is cheap.
**Stable** = settled: other things depend on it, so changing it is costly and
needs the maintainer's approval. Only the maintainer moves a term to
Provisional or Stable. Names marked *(name open)* may change.

Every term below is Draft: this glossary was written in one pass from the
design documents and awaits the maintainer's first review.

## The product

| Term | Status | Meaning |
|---|---|---|
| **Luma HUD** | Draft | The product: the status-line tool this repository builds. One executable, `luma-hud`, that the harness runs to render the HUD and that a person runs for companion commands, typed as `hud` (ADR-0005). Never bare "Luma", which is the family. |
| **Luma** | Draft | The family of tools from LumaWorkshop and LumaCorp that Luma HUD belongs to, the product is always "Luma HUD". |
| **HUD** | Draft | The heads-up display that Luma HUD keeps in the harness's status line for the length of a session. It stays in view, refreshes itself, and can be expanded and put back. Each update, the renderer prints a new composite into it. Named for the aviation idea: what matters, shown where you are already looking. Not the product, which is always "Luma HUD", and not the command, which is `hud`. Not the status line itself and not any other tool's display; claude-hud, the plugin by Jarrod Watts, is always named in full. |
| **Renderer** | Draft | One short-lived run of `luma-hud`, started by the harness, that reads a harness snapshot, collects what its segments need, prints the composite and exits. No background service (ADR-0002). |
| **Companion command** | Draft | A `luma-hud` subcommand run by a person, a skill or a script rather than by the harness: to expand the HUD, to check setup, to show settings. Companion commands never print a composite. |

## The harness

| Term | Status | Meaning |
|---|---|---|
| **Harness** | Draft | The agent harness that runs the renderer and supplies the harness snapshot: Claude Code first. Say "harness" when a statement should hold for any of them, and "Claude Code" only for what is specific to it. Not "host", which is a machine or a Git service, and not "agent", which is the model at work. |
| **Status line** | Draft | The harness's row at the bottom of the terminal that runs a configured command and shows what it prints. Claude Code's term. The status line belongs to the harness; the HUD is what Luma HUD puts in it. |
| **Harness snapshot** | Draft | The JSON the harness pipes to the renderer's standard input for one update: model, context window, cost, usage windows, workspace and the rest. One per update, read once, by that harness's package. Its fields are listed in [prior-art.md](design/prior-art.md) and the [data catalog](design/agent-session-data-catalog.md). |
| **Normalized snapshot** | Draft | Luma HUD's record of one update, built from the harness snapshot by that harness's package. It has the same fields whatever the harness, and missing values are already resolved. Segments and the renderer see only this. |
| **Update** | Draft | One invocation of the renderer by the harness, caused by an event (a new assistant message, compaction finishing, a permission change) or by the refresh interval. The harness debounces events by 300 ms and cancels a renderer that is still running when a new update supersedes it. |
| **Refresh interval** | Draft | The harness setting that adds time-based updates to event-based ones, in whole seconds. Off by default; Luma HUD turns it on only when a segment needs it. Claude Code's term (`refreshInterval`). |
| **Compaction** | Draft | The harness summarising the conversation to free context. **Auto-compact threshold** is the context size at which the harness compacts on its own; since Claude Code 2.1.336, context used is measured against it, not against the full window. Claude Code's term. |

## What Luma HUD shows

| Term | Status | Meaning |
|---|---|---|
| **Segment** | Draft | One piece of content in the composite, such as the model's name or the context gauge, named `facet.segment_name`: `model.effort`, `context.gauge`. Like a React component: a function given the normalized snapshot and collected data, which never fetches anything itself, and returns its text, or nothing to hide itself. It belongs to one facet, shows never, always or auto, and is placed by its segment group. There are no segment parts. |
| **Style class** | Draft | A word for an outcome, carried by a segment, that sets its color: `warn`, `critical`, `error`, `unknown`, `added`, `removed`. `critical` is a threshold that says act now, though nothing is wrong; `error` is something that went wrong; `unknown` is a value that cannot be read, colored only when a person asks; `added` and `removed` are lines or files added and removed, as Git shows them. For now `unknown` takes the `warn` color, `error` and `removed` the `critical` color, and `added` green, as GitHub shows additions. Like a semantic CSS class: named for the outcome, never for an element, so `warn` and never `model`. One per segment, never combined. Color only: how loud is emphasis. What the color is, is the color scheme's. The set is open, and small: about 3 to 20. |
| **Emphasis** | Draft | How loud a segment is: dim, normal or strong. Normal when not set. Separate from the style class, which sets color, so a segment can be `critical` and strong. The color scheme decides how each looks, usually dim and bold; under `NO_COLOR` there is none. |
| **Color scheme** | Draft | The look of every style class, and of emphasis, for one kind of background. Luma HUD ships five: no-color, dark, dark-dim, light and light-dim. A scheme may set emphasis as well as color. A person chooses one by name, and can change each style class's color per scheme, never per segment. Like a stylesheet, or Vim's colorscheme. |
| **Composite** | Draft | The assembled output of the segments that are on, as the renderer prints it for one update: the lines it takes. |
| **Anatomy** | Draft | A drawing of the composite with each piece pointed out and named in plain words, so someone who knows none of Luma HUD's words can say what they want changed. Drawn by Luma HUD, which knows where each piece starts and ends. |
| **Priority order** | Draft | The order segment groups fill lines, set by Luma HUD: the first group goes first on the first line. With backfill, a later group may fill a gap an earlier one left. |
| **Line** | Draft | One line of the composite. Fits within the harness's columns minus the margin the harness documents, and is never wrapped. |
| **View** | Draft | A saved set of settings: which facets are off, and each segment's choice, conditions and other settings, such as when it takes a color. Not which colors are used, which is the color scheme's, nor the preferred line max, nor display choices for the whole composite: the scheme, the separator, the gauge's cells. A person names, saves and loads views. Loading one gives exactly what was saved; changes never alter a saved view until it is saved again. A view can be the starting point. Not a preset. |
| **Starting point** | Draft | What a new session starts with: any view or any preset. Out of the box, the *balanced* preset. A person can make any view or preset the starting point. Replaces *default view*, since the starting point can be a preset. |
| **Gauge** | Draft | A run of bar glyphs showing a percentage: `▓` filled, `░` empty. Say "gauge", not "bar", which also means the menu bar and the status bar. |
| **Segment group** | Draft | Segments that keep their order and move around together, almost always on one line. A segment group owns layout: the order of its segments, what goes between two of them (a space, a separator or nothing), and how it shrinks when too long. Usually one segment group per facet, but not necessarily. Named `group.group_name`, such as `group.model`, and may hold segments of more than one facet. Luma HUD designs segment groups; a person never writes one. In code and config, `groups`. |
| **Facet** | Draft | A dimension of concern, such as context, usage, Git, cost, project, or *meta*, which is about Luma HUD itself. Like a tag: each segment belongs to one facet, and turning a facet off turns off all its segments. A facet places nothing; layout is the segment groups'. |
| **Auto** | Draft | A segment's choice to show only while it is relevant, and hide when it is not. It is relevant when any of its ticked conditions is true. The other choices are *never* and *always*. Each segment's conditions for relevance can be different, unique to that segment or its facet. Written `show = "auto"`, with the ticked conditions in `show_when`. |
| **Condition** | Draft | A situation in which a segment is worth showing, such as "changes are uncommitted" for the branch. Curated by Luma HUD, a few per segment, never written by a person. Conditions are joined by *or*, may take a number, and each carries a tag: warn, critical or situational. |
| **Required** | Draft | A segment always shown, so the composite is never blank. For now, only the model. |
| **Preset** | Draft | A set of choices Luma HUD gives a person to apply in one step, by the tags on conditions: minimal, balanced, detailed. Applying one changes the settings in use. A preset is not a view: it can't be saved over or changed, and it isn't one of a person's views. But it behaves like one when applied, so when a person asks what they can load, presets are shown beside their views, as alternatives. |
| **Preferred line max** | Draft | How many lines a person would like the composite to take, at most. A preference that guides the agent, which asks before going over it; `render` never enforces it. One setting for everywhere, never part of a view. |
| **Separator** | Draft | A glyph that may go between two segments in a segment group, or between segment groups on the same line. The glyph only: the spacing around it is layout, decided by the segment group, and almost always a space either side. Never a line break. One setting for everywhere, `layout.separator.default`, built-in `\|`. |
| **Formative signal** | Draft | A segment or hint whose job is to change what the person does next, or to teach a habit, rather than to report state: a compaction hint, a delegation ratio, a trend across sessions. Named for principle 9 of the [vision](design/design-principles.md). |

## Data

| Term | Status | Meaning |
|---|---|---|
| **Native** | Draft | A value the harness reports in the harness snapshot. The catalog's term. Native values are facts, as the harness reports them. |
| **Untrusted text** | Draft | Text not written by Luma HUD, such as a branch name or a path, stripped of control characters before it is shown, so it cannot recolor or hide the composite. |
| **Collected** | Draft | A value Luma HUD reads from somewhere other than the harness snapshot: Git, the operating system, hooks, the transcript, an integration. Every collection has a deadline and a cache. Collection costs time on every update, so a segment collects only what it shows. |
| **Calculated** | Draft | A value Luma HUD derives from native or collected values, such as a rate or a trend. The catalog's term. Shown as a calculation, not as a fact, where the difference matters. |
| **Estimate** | Draft | A calculated value the harness could have reported differently, such as a cost Luma HUD computed itself. Always marked as an estimate. Luma HUD prefers the harness's value and estimates only when the harness has none. |
| **Unknown** | Draft | A value Luma HUD cannot read right now. Shown as unknown, or the segment hidden, never guessed from an earlier value or a default. |
| **Cached** | Draft | A collected value kept from an earlier update, under a time-to-live or a change check such as `.git/HEAD`'s modification time. Caches are small, keyed by session, and removed when stale. |
| **Context used** | Draft | The share of the context window in use, as the harness reports it in `used_percentage`. Always "used", never "left" or "remaining". Never bare "usage". |
| **Usage window** | Draft | One of the harness's subscription limits: the **five-hour window** or the **seven-day window**, each with a percentage used and a reset time. Absent for API-key accounts. Say "usage window" or name the window; never bare "usage" or "rate limit". |
| **Session cost** | Draft | The harness's `cost.total_cost_usd` for this session, at list price. Native, so never estimated when present. |
| **Effort** | Draft | The harness's reasoning effort setting for the model: `low`, `medium`, `high`, `xhigh` or `max`. Shown after the model. Claude Code's term. Shown by the segment `model.effort`. |
| **Model name** | Draft | A model as Luma HUD looks it up: its id from the harness, normalized the same way however the model was reached, directly, through a cloud or through a gateway. Lowercase; the routing prefix and the date and build suffixes removed; dots as hyphens: `claude-sonnet-4-5`. Matched by its longest prefix, so `claude-sonnet` covers every Sonnet. Not the name shown on the line, which is the harness's own, such as `Sonnet 4.5`. |
| **Model table** | Draft | The numbers that differ by model, such as where a model's context turns warn, kept as data in Luma HUD's code, each citing its source. Keyed by model name. A person can override an entry in their settings as `[models.<name>]`, but almost never will. |
| **Session** | Draft | One conversation in the harness, from start or resume until the harness closes it, with one `session_id`. Luma HUD's caches and expanded-view state are keyed by it. |

## The project

| Term | Status | Meaning |
|---|---|---|
| **Maintainer** | Draft | The person who approves terms, requirements and decisions. |
| **Catalog** | Draft | [agent-session-data-catalog.md](design/agent-session-data-catalog.md): everything Luma HUD could show, with its source and a display priority. A catalog of candidates, never a plan to show them. |
| **Platform** | Draft | An operating system Luma HUD runs on: macOS, Linux, Windows. |
| **Release** | Draft | Only ever a published version of software. Never used for our own concepts. |

Chain: the **harness** runs the **renderer** once per **update** with a
**harness snapshot**, turned into a **normalized snapshot**; the renderer
evaluates each **segment** that is on, in its **segment group**, each
returning its text with a **style class**; the renderer places the groups in
**priority order**, applies the **color scheme**, and prints the
**composite** into the **HUD**.

## Rules

- **The glossary is the source of truth for terms, not for design.** An entry
  says what a term means, never where else it's used or what another document
  says. When the design needs a term to mean something different, the glossary
  changes first, with approval, and then everything uses the new meaning.
- **Never say bare "usage".** Say context used, a usage window, or session
  cost. Other tools use "usage" for all three.
- **"Status line" is the harness's; "HUD" is Luma HUD's.** The harness owns the row;
  Luma HUD owns what is in it.
- **Say "used", never "left" or "remaining",** for every percentage.
- **Never show an estimate as a fact, and never guess an unknown.** If a value
  can't be read, say so or hide the segment.
- **Never say bare "snapshot".** Say harness snapshot for the JSON the
  harness sends, or normalized snapshot for what segments see.
- **Never name Luma HUD's own concepts** palette (elsewhere it means raw
  colors), theme, role, component, element, widget or module. Say color
  scheme, style class, segment and segment group. Never say token for them
  either: a token is the model's.
- **Never say "bar" for a gauge,** and never say "HUD" for another tool's
  display.
- **Free-text descriptions never drive tooling logic.** They're for people and
  the agent, at most to help identify what someone means.

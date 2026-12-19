# Segment research

How a segment is shaped: what it is handed, what it returns, how it is
styled and named, and how the composite fits the terminal. This document
holds what was agreed, what is still open, and the ideas weighed.
**Draft, awaiting the maintainer's review.** Nothing here binds until a
decision record adopts it; most of it now has:
[ADR-0019](../decisions/ADR-0019-the-segment-contract-data-in-styled-text-out.md),
the segment contract, and
[ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md),
segment groups. *Brought up to the pivot on 2026-12-18: segment parts,
view layouts and full views are gone, summed up in Dead ends.*

Terms are the [glossary](../glossary.md)'s. Which segments are worth showing
is [research-hud.md](research-hud.md) and the
[catalog](agent-session-data-catalog.md); how a gauge is drawn is
[research-gauge.md](research-gauge.md).

## The model

Follow the basic best practice of React, CSS and HTML, highly simplified:

| Web | Luma HUD |
|---|---|
| A React component, given props | A segment, given the normalized snapshot and collected data. It never fetches. |
| A returned element with a class name | Returned styled text, with a style class or none |
| A CSS class library named for meaning: `.error`, not `.red-text` | A few style classes, each named for an outcome: `warn`, never `model` |
| A stylesheet per theme | A color scheme giving each style class its look |
| The rendered page | The composite |

## Agreed, and where it now lives

Agreed with the maintainer on 2026-12-17 and 2026-12-18.

**Segments** (ADR-0019)

- **Segments are decorators.** Data in, styled text out. A segment never
  reads files, runs commands or checks the clock; the renderer gathers all
  of that first, under one deadline (ADR-0015), so a saved harness snapshot
  and a fixed time are all a test needs.
- **A segment draws one thing,** a string or a gauge. There are no segment
  parts: what was a part is its own segment, named `facet.segment_name`,
  such as `model.effort`.
- **Segments know nothing of other segments,** nor of the width. Anything
  that looks at the whole composite is the renderer's or a segment group's.
- **Unknown values hide the segment, or show it as unknown;** a segment that
  crashes is hidden and logged, and the rest renders.
- **Untrusted text,** such as a branch name, has control characters stripped,
  so it cannot recolor or hide the composite. From Starship.
- **Decoration belongs to its segment.** The parentheses in `(high)` belong
  to `model.effort`, and vanish with it. No format language.
- **The segment decides when; the color scheme decides how it looks.** A
  segment's code says which style class applies under which condition, and
  reports which of its conditions are true; settings supply the numbers
  behind a condition; the color scheme maps a class to a look. Conditions are
  code, never a template a person writes.
- **Whether a segment shows is the renderer's,** by the person's never,
  always or relevant (ADR-0017). A segment not shown is never called.
- **The gauge is drawn from props,** `Percent` and optional `Cells`, so the
  glyphs and breaks of [research-gauge.md](research-gauge.md) apply
  everywhere.

**Style classes and emphasis**

- **A segment names a style class, never a color:** at most one, never
  combined. A need for two outcomes at once is met by a new style class.
- **Style classes name outcomes, never elements.** The set is open and
  small: `warn` and `critical` for thresholds, `error` only for Luma HUD's
  own failure (glossary, *Style class*), `unknown`, for a value that
  cannot be read, when a person asks for it to be colored, and `added` and
  `removed`, for Git's lines and files. Adding one is a
  name and a line in each color scheme; a class a scheme does not define
  renders plain.
- **Few colors, agreed with the maintainer on 2026-12-18:** for now
  `unknown` takes the `warn` color, `error` and `removed` the `critical`
  color, and `added` green, as GitHub shows additions, so every scheme has
  three: amber, red and green.
- **Color and emphasis are separate axes.** A style class says the color;
  emphasis says how loud: dim, normal or strong. A scheme maps each, and
  under no color there is neither.

  | Axis | Values | The color scheme maps it to |
  |---|---|---|
  | Style class | `warn`, `critical`, `error`, `unknown`, `added`, `removed`, or none | A color: `unknown` as `warn`, `error` and `removed` as `critical`, `added` green, for now |
  | Emphasis | dim, normal (default), strong | Dim, nothing, bold |

- **Start plain.** Nothing is dimmed or emphasized by default, the
  separator included. Emphasis is added where it earns its place.

**Segment groups and the separator** (ADR-0018)

- **Segment groups lay out the composite,** designed by Luma HUD: segments
  in order, sharing a line; never nested. A group owns what goes between two
  of its segments, a space, the separator or nothing, and whether it
  backfills and how it shrinks. Keys are added one at a time, each when a
  real design needs it.
- **Only showing segments count:** no separator leads or trails, and a group
  whose segments all hide takes its separator with it.
- **The separator is a glyph only,** `layout.separator.default`, `|` unless
  set; spacing around it is the group's. It is never a line break.

**Settings**

- **One settings table:** each setting has a key, a default, a check and a
  description, and a test fails if one lacks a description. From claude-hud.
- **Settings are keyed by segment name;** a segment sees only settings about
  its value, such as a condition's number.
- **Unknown setting keys are reported,** by `doctor`, never on the composite
  ([research-settings.md](research-settings.md), S7).

## Styling: color schemes

The model is lightweight CSS: a segment carries a style class, the way an
HTML element carries a class, and a color scheme maps each class to a look,
the way a stylesheet does.

```toml
# a color scheme, roughly: dark backgrounds, dim
[classes]
warn     = { fg = "yellow" }
critical = { fg = "red", bold = true }
```

- **Luma HUD ships five schemes:** no-color, dark, dark-dim, light and
  light-dim (proposal, P34). A person chooses one, and can change each style
  class's color per scheme, never per segment.
- **A scheme records its background,** dark or light; there is no separate
  background setting. Color modes, full, muted and none, were folded into
  schemes.
- **`NO_COLOR` and output that is not a terminal** force no color.
- **A small vocabulary for scheme entries,** such as a named color, a
  256-color number or a hex value, plus bold and dim. Its exact words are
  for the maintainer's sign-off.

### Light and dark

- **Named terminal colors adapt on their own.** The terminal's own theme
  decides what "yellow" looks like on its background.
- **Dim schemes want quieter hues,** likely 256-color or exact values, which
  do not adapt: a soft yellow that reads on black can vanish on white. So a
  dim scheme works on one background, and needs a twin for the other.
- **Detecting the background is hard here.** The renderer's output goes to
  the harness, not to the terminal, so it probably cannot query the
  terminal's background. Possible aids: `COLORFGBG`, set by some terminals;
  Claude Code's own theme setting, which is outside the harness snapshot and
  so restricted by ADR-0004. None of this is tested, which is why dark or
  light is a person's choice.

## Fitting the terminal

**Settled with the pivot** (R2, R37 to R40): a segment group that does not
fit falls to the next line; only past the preferred line max do segments
that support it shrink, by their own design; nothing asked for is lost.
The mechanisms weighed before that, kept for their reasons:

| Mechanism | What it is | What became of it |
|---|---|---|
| Drop whole segments | Drop from the end of the priority order | Rejected: it loses what was asked for |
| Drop segment parts first | Parts carry a drop order | Gone with segment parts |
| Short and long forms | A segment offers a short form | Lives on as shrinking, by a segment's design |
| Max width per segment | A cap, the segment truncating itself | The renderer shrinks, by the segment's design; a segment never cuts its own text |
| Whole-line cleanup | The renderer tidies the result | Belongs to the renderer and segment groups |

## What Starship and claude-hud do

Read from their source and documentation on 2026-12-17. Both are far more
configurable than Luma HUD means to be; this records what each does with
segments, pieces of a segment, color and settings, and what Luma HUD takes
or leaves. Points marked *unverified* came from a summary of pages that were
not read in full. Each tool's own words are used in its column.

| | Starship | claude-hud |
|---|---|---|
| Unit of output | A module holds a list of segments. A segment has text, a kind (text, untrusted, verbatim, fill) and a style; an empty style means the module's. | An element is a function that returns a string with ANSI codes already in it, or null to hide. |
| Pieces in one unit | Each module names its variables: `claude_model` has `model` and `effort`; `claude_context` has `gauge` and `percentage`. | Built by hand: the bar's filled run in the severity color, its empty run dim, the percent in its own color. |
| Color | Style strings per module: `bold yellow`, `fg:208`, `#bf5700`. A *palette* names raw colors (`mustard = "#af8700"`). No light or dark. | A `colors` section: `warning`, `critical` and `label` are outcomes, but `model`, `project` and `git` are elements. No light or dark. No `NO_COLOR` in the files read. |
| Layout | Format strings: `[$gauge $percentage]($style)`, with `( ... )` groups that vanish when their variables are empty. | Fixed layouts plus about a hundred settings, element order and merge groups. |
| Setting names | The same few on every module: `format`, `style`, `symbol`, `disabled`. Threshold tables: `threshold`, `style`, `hidden`. | Flat: `display.showContextBar`, `display.contextWarningThreshold`, `gitStatus.pushWarningThreshold`. |
| Too wide | No global handling. Some modules have `truncation_length` and `truncation_symbol` (*unverified* for `directory`). | Per-element caps with `…` (added directories at 24 characters), and wrapping. Whether it drops elements was not confirmed. |
| Validation | Not read. | One table of key, check and description; a test checks every key has a description. Unknown keys are dropped silently. |

**Taken:** inherited style classes, later dropped with segment parts;
untrusted text; decoration that vanishes with its segment; style classes
that name outcomes; one settings table; a small vocabulary for scheme
entries.

**Left:**
- **Format strings.** Starship's way of making anything possible; the
  flexibility Luma HUD does not want.
- **Palettes of raw colors under style classes.** Style classes are already
  the one layer of indirection Luma HUD needs.
- **Element colors** such as claude-hud's `model: cyan`. They turn style
  classes into per-segment color, which R19 rules out.
- **Flat setting names.** Segment names, `facet.segment_name`, do better.
- **Dropping unknown keys silently.** Reported instead.

## Open questions

1. The vocabulary for color scheme entries: the exact words, for the
   maintainer's sign-off.
2. Which further style classes, if any, beyond `warn`, `critical`,
   `error` and `unknown`. Named by the maintainer on 2026-12-18, for after
   the MVP: `normal`, perhaps blue, and `success`, perhaps green, each also
   a value of `color_when`. `added` and `removed` became classes the same
   day; which Git marks use them is for the Git segment group's design.
3. Whether a color scheme can target a segment as well as a style class, the
   way CSS targets an id as well as a class. Not needed to start, and against
   "never per segment" unless a real need appears.
4. Whether "Luma HUD is Powerline-style" holds: Powerline's segments return
   pieces with highlight groups mapped by a colorscheme. From memory, not
   checked.

Answered since: the first style classes (`warn`, `critical`, `error`); how
the composite shortens (falling, then shrinking); which schemes ship (five);
R19 (replaced); how a segment is turned on (never, always or relevant); how
an unknown key is reported (by `doctor`).

## Dead ends

- **Segment parts,** agreed on 2026-12-17 and dropped with the pivot on
  2026-12-18: a segment returned named pieces, each with a part path such as
  `model.effort`, its own style class inherited from the segment, and
  settings keyed by part path. Dropped because every setting would have to
  say "a segment or a segment part", and parts carried layout, attaching and
  dropping first, that belongs to segment groups. Each piece is now a segment.
- **View layouts, and full views' layouts,** a view's list of segment groups
  with per-group and per-item tables for labels, prefixes and alignment, and
  a separator default per kind of view. Gone with slim and full views;
  segment groups are Luma HUD's own data instead (ADR-0018).
- **A segment part's on-off key,** `percent = false` under `[context]`,
  replaced by `disabled = true` on its own key, since TOML cannot make one
  key both a switch and a table; then by never, always or relevant.
- **ADR-0010, withdrawn unreviewed.** An agent wrote it from little
  direction. It fixed one style per segment, exactly four styles (Plain,
  Identity, Warn, Alert), and segments blind to width with only
  whole-segment dropping. The maintainer rejected each as a rule made before
  it was understood. Kept from it: the renderer gathers, segments are pure,
  unknowns hide, crashes are contained.
- **Names weighed and rejected on 2026-12-17:**

  | Rejected | For | Why not |
  |---|---|---|
  | module | segment | Starship's word only; collides with Go modules. |
  | component | a piece of a segment | In React the component is the segment, not the piece it returns. |
  | span, field, token, slot, sub-segment | a piece of a segment | Tracing spans; snapshot fields; LLM tokens; a placeholder filled by others; implies nesting. |
  | role, style | style class | Role was a placeholder. Bare style is Starship's word for a color spec. |
  | palette, theme | color scheme | Palette means raw colors everywhere else. Theme suggests layout and fonts. |
  | appearance | a style class's look | Not needed once the name is style class: the look is just the color scheme's entry. |
  | background, color mode | color scheme | Folded in: a color scheme records its background, and color modes became schemes. |
  | layered style classes | one per segment | Order-dependent merges for little gain. |
  | subtle | a style class | It was dim emphasis, not an outcome. |
  | HUD, line, display, readout, frame | composite | HUD is the product and the persistent display; line implies one line; display is also a verb; readout and frame weighed, composite preferred. |

# Segment research

How a segment is shaped: what it is handed, what it returns, how it is
styled and named, and how it shortens. This document holds what the
maintainer has agreed, what is still open, and the ideas weighed, so the
segment interface is decided against evidence rather than made up early.
**Draft, awaiting the maintainer's review.** Nothing here binds until a
decision record adopts it.

Terms are the [glossary](../glossary.md)'s: segment, segment part, part
path, style class, color scheme, composite and untrusted text were added on
2026-12-17 from this document. Which segments the composite carries is
[research-hud.md](research-hud.md); how a gauge is drawn is
[research-gauge.md](research-gauge.md).

## Agreed so far

Agreed in conversation on 2026-12-17. To be confirmed by record.

**The model.** Follow the basic best practice of React, CSS and HTML, highly
simplified:

| Web | Luma HUD |
|---|---|
| A React component, given props | A segment, given the normalized snapshot and collected data. It never fetches. |
| Returned elements with class names | Returned segment parts, each with a style class or none, which inherits |
| A CSS class library named for meaning: `.error`, not `.red-text` | 3 to 20 style classes, each named for an outcome: `warn`, never `model` |
| A stylesheet per theme | A color scheme giving each style class its look |
| The rendered page | The composite |

Everything below follows from this.

- **Segments are decorators.** Presentation only: data in, decorated text
  out. A segment never reads files, runs commands or checks the clock. The
  renderer gathers all of that first and hands it in, so a test can feed a
  saved harness snapshot and a fixed time and always get the same answer.
- **Collection happens up front**, under one deadline, before any segment
  runs. Tentative.
- **Unknown values hide the segment part or segment** by default.
- **A segment that crashes is hidden and logged**, and the rest of the
  composite renders.
- **A segment has segment parts.** `model` has name, version and effort.
  Each has a part path, `model.effort`, which is a predictable breadcrumb.
- **Segment parts can have settings, keyed by part path.** Settings about
  the value sit on the segment; settings about display sit on the segment
  part. Context used turns yellow at the same point in the gauge and the
  percent, so its thresholds belong to `context`, and `context.percent` is a
  segment part that can be off:

  ```toml
  [context]
  thresholds = { warn = 70, error = 85 }
  percent = false

  [model]
  effort = true
  version = false
  ```

  *Superseded for v0.3 on 2026-12-17:* a segment part is turned off with
  `disabled = true` on its own key, `context.percent.disabled`, since TOML
  cannot make a key both a switch and a table; and context's thresholds
  are in tokens, by model. See [research-settings.md](research-settings.md),
  S2 and S11.

- **Segments know nothing of other segments.** Anything that looks at the
  whole composite belongs to the renderer.
- **A segment names a style class, never a color.** "Make this look like an
  error," not "make this red." The color scheme decides what an error looks
  like.
- **Style classes are per segment part.** A segment can mark one segment
  part as an error and leave the rest alone. Context at 92%: the gauge is
  `error`, the percent stays plain. Model at max effort: `model.effort` is
  `warn`, `model.name` stays `subtle`. Never all or nothing.
- **One style class per segment part, never combined.** Bold and dim are
  not outcomes; they are how an outcome looks, so they belong in the color
  scheme. A need for two outcomes at once is met by a new style class.
- **A segment part with no style class inherits the segment's.** It
  replaces rather than merges. Most segment parts name nothing; only the one
  that matters says `error`. From Starship.
- **Untrusted text.** A branch name, a path, anything not written by Luma
  HUD has control characters stripped before it is shown, so it cannot
  recolor or hide the composite. From day one. From Starship.
- **Decoration belongs to its segment part.** The parentheses in `(high)`
  are part of `model.effort`, so they vanish with it. No format language.
- **Style classes name outcomes, never elements.** `error`, `warn`,
  `highlight`; never `model` or "model blue". The set is open and grows by
  adding a word and its entry in each color scheme. Nothing is colored per
  element.
- **The segment decides when; the color scheme decides how it looks.** Like
  a React component setting a class name, in a very basic way. The
  segment's code says which segment part takes which style class under which
  condition; settings supply the numbers behind a condition where there are
  any; the color scheme maps the style class to a look. The conditions are
  code, not a template language a person edits: a person can change a
  threshold, not write a rule.

  ```go
  // in the model segment, roughly
  {Name: "effort", Text: "(" + s.Effort + ")", Class: when(s.Effort == "max", "warn")}
  ```

  | Who | Says | Example |
  |---|---|---|
  | The segment, in Go | Which segment part, which style class, when | `effort` is `warn` when effort is `max` |
  | Settings | The numbers behind a condition | `[context] thresholds = { warn = 70, error = 85 }` |
  | The color scheme | What each style class looks like | `warn` is yellow |
- **On and off are the renderer's.** A segment that is off is never
  called. A segment always returns all its segment parts, and the renderer
  drops the ones that are off. A segment sees only settings about its value,
  such as thresholds.
- **One settings table.** Each setting has a key, a default, a check and a
  description, and a test fails if any setting lacks a description. From
  claude-hud; fits [add-a-setting](../policy/add-a-setting.md). It can also
  drive a companion command that lists the settings.
- **Width caps are per segment part, with an ellipsis, where needed.** Most
  segment parts cannot grow and need none. A cap is not the whole answer to
  shortening.
- **Unknown setting keys are reported** by default in the MVP. Once Luma HUD
  is stable the default may become silent, with a setting to keep
  reporting.
- **A view has a view layout: a list of segment groups.** A segment
  group is a list of segments. Inside a group, segments join with a space; between groups on
  the same line, with the separator. Only the view knows which segments are
  neighbors, so only the view decides: a segment never asks for or against
  a separator, because in another view its neighbor differs.

  ```toml
  # slim.core, as Luma HUD ships it; not a user setting
  [layout]
  groups = [ ["model", "context"], ["five_hour"] ]

  # full.git, later: groups are lines; illustrative
  [layout]
  groups = [
    [ { segment = "branch", label = "Branch" }, "ahead_behind" ],
    [ { segment = "uncommitted", label = "Uncommitted" } ],
  ]
  ```

  ```
  Opus 4.5 (high) ▓▓░░░ 42% | 5h 37%
  ```

  - **Separators go only between groups that are showing**: never leading,
    never trailing, and a group whose segments all hide takes its
    separator with it. A layout of single-segment groups is the plain
    "separator between every segment" case.
  - **An item is a segment name or a table.** Bare names keep simple views
    simple. A table's keys are added one at a time, each when a full view's
    design needs it: `label`, perhaps `align` or `gap`. None is defined
    yet. The `label` above is illustrative.
  - **Groups decide separation; items never do.** A per-item key such as
    `after = "separator"` was considered and folded into groups: it says
    what ending a group already says, and the two could contradict.
  - **A separator is never a line break.** It is always a glyph on one
    line, between segments on that line. Full views handle line breaks and
    alignment themselves, as layout.
  - **A group is a list or a table.** Full views may want each group
    separated, aligned or framed differently, in the manner of basic CSS. A
    group table overrides the view's defaults for that group. Its keys,
    like an item's, are added one at a time when a full view's design needs
    them. Illustrative only, none defined:

    ```toml
    [layout]
    groups = [
      { segments = ["context"], prefix = "Context  ", align = "left" },
      { segments = ["skills", "mcp"], prefix = "Loaded   " },
    ]
    ```

    | Level | Simple | Table | Example keys, none defined |
    |---|---|---|---|
    | Group | `["model", "context"]` | `{ segments = [...], ... }` | `prefix`, `suffix`, `align`, whether its segments are separated |
    | Item | `"model"` | `{ segment = "model", ... }` | `label` |

  - **Two guardrails** against a layout engine: three levels and no
    nesting, so groups never hold groups; and every key arrives with a real
    full-view design that needs it, recorded when it does.
  - **One separator default, for every view**, slim and full: the
    setting `layout.separator.default`, built-in default `|`:
    ASCII, always one column. In code, `layout.separator` is the separator in effect
    at a given spot: the default, unless a view or segment overrides it or
    uses none. Overriding is allowed but should have a reason; most places
    use the default.

    ```toml
    # the person's settings
    [layout.separator]
    default = " | "
    ```

    `default` sits under the thing it is the default of, as `slim.default`
    and `full.default` do, and leaves room for siblings such as a
    plain-text variant. A separate default for full views waits until one
    is wanted, which is not expected. Names dropped on the way:
    `default_layout_separator` and `layout.default_separator`, flat
    compounds; `slim.separator`, which existed only while a full view's
    separator might have been a line break.
  - **Segment parts that belong together**, such as the gauge and its
    percent, are one segment and never separated.
  - **The maintainer's requirements for the separator** (2026-12-17), to
    be tried in action before anything firmer:
    1. A person can set a default separator.
    2. Views and segments decide when and where to use the default
       separator.
    3. Each segment can define where the separator goes. Read as: within
       its own output, between its own segment parts, since a segment
       knows nothing of its neighbors. Between segments, the view decides.
       Either may override the default or use none.
    4. Full views use newlines and alignment that have nothing to do with
       the separator. The separator is only for segments that want
       separating on the same line.

    So a line break is never "the separator"; the earlier idea of a full
    view setting its separator to a line break is withdrawn. How full views
    break lines and align is layout, decided per view as their designs
    need it.
  - *View layout* and *segment group* entered the glossary on 2026-12-17,
    qualified because bare *layout* and *group* are everyday words. The
    config keys stay short: `layout`, `groups`. "Layout" will invite additions; each comes from
    a real full-view design, never in advance.
- **Color and emphasis are separate axes.** The maintainer's direction,
  2026-12-17. A style class names the outcome and so the color; emphasis
  says how loud. A segment part carries at most one of each, and each
  inherits from the segment.

  | Axis | Values | The color scheme maps it to |
  |---|---|---|
  | Style class | `warn`, `error`, ... or none | A color |
  | Emphasis | dim, normal (default), strong | Dim, nothing, bold |

  ```go
  {Name: "effort", Text: "(max)", Class: "warn"}                     // yellow, normal weight
  {Name: "gauge",  Text: "▓▓▓▓▓", Class: "error", Emphasis: Strong}  // red, bold
  {Name: "name",   Text: "Opus 4.5", Emphasis: Dim}                  // no color, dimmed
  ```

  `subtle` is retired as a style class: it was dim emphasis. "Strong" is
  HTML's word for important, usually bold; "highlight" was set aside
  because it usually means a background color. The none color scheme
  drops both. *Emphasis* is a candidate glossary term, and *Style class*
  would be reworded to cover color only.
- **The gauge is a child component, with props.** Leaning, not decided;
  to be settled once seen in action. A segment says "a gauge at 40"; the
  renderer draws it, so the glyphs, cell count and increment breaks of
  [research-gauge.md](research-gauge.md) apply everywhere.

  ```go
  {Name: "gauge", Gauge: Gauge{Percent: 40}}             // <Gauge percent={40} />, default cells
  {Name: "gauge", Gauge: Gauge{Percent: 40, Cells: 10}}  // <Gauge percent={40} cells={10} />, fixed
  ```

  `Percent` is required; every other prop is optional. An omitted prop is
  the default, which the renderer may adapt, such as narrowing five cells
  to three when the line is tight. A given prop is honored as written.
  New props arrive when a need does, as layout keys do.

  | | `gauge.Draw(40, 5)`, a shared helper | A gauge part with props |
  |---|---|---|
  | Percent and width | Yes | Yes |
  | Percent alone | Every caller picks a width | Yes: the default, adaptable |
  | Glyphs and charset in one place | Yes, the charset passed through every segment | Yes, applied by the renderer |
  | Renderer can narrow it | No: it is already text | Yes, when the width was not fixed |

  Text is the default kind of segment part; gauge is the second, because
  it is already needed. Further kinds arrive only with a real need. Starship
  gives its segments a kind in the same way.
- **Start plain.** Nothing is dimmed or emphasized by default, the
  separator included. Emphasis is added where it earns its place, later.
- **The output is the composite.** One line by default, more in the
  full view. The HUD is what a person keeps in view all session; the
  composite is what it shows at one update.

## Styling: style classes and color schemes

The maintainer's model is lightweight CSS. A segment part carries a style
class, the way an HTML element carries a class. A color scheme maps each
style class to how it looks, the way a stylesheet does.

```toml
# a color scheme: muted, dark backgrounds only
backgrounds = ["dark"]

[classes]
subtle = { dim = true }
warn   = { fg = "yellow" }
error  = { fg = "red", bold = true }
```

- **Style classes are open.** A style class is a name, not a fixed list in
  code. Adding one is a new name and a line in each color scheme. A style
  class a color scheme does not define renders plain, so a missing entry
  never breaks the composite.
- **Start with two or three style classes**, enough to prove more than one
  works. Candidates: `subtle` for identity segment parts such as model and
  branch, `warn` and `error` for thresholds.

  *Changed on 2026-12-18:* thresholds that say act now take `critical`,
  and `error` is kept for something gone wrong, such as the `[Error]`
  line. Agreed with the maintainer, with the glossary's *Style class*.
- **A color scheme records its backgrounds**: light, dark or both. There is
  no separate background setting.
- **Color mode is retired.** Full, muted and none, proposed in
  [research-gauge.md](research-gauge.md), *Color modes*, become color
  schemes: a full scheme, muted schemes, and none for no color and no SGR.
  `NO_COLOR` and output that is not a terminal still force none.
- **The default color scheme works on both backgrounds**, because the
  renderer probably cannot detect the background. That means the scheme
  built from named terminal colors, not a muted one. A muted scheme is a
  choice made once, knowing one's background.
- **Not user-editable in the MVP.** Luma HUD ships the color schemes. A
  person chooses one by name, nothing finer. R19, reworded, allows this.
- **A small vocabulary for color scheme entries**, such as a named color, a
  256-color number or a hex value, plus bold and dim. Only Luma HUD's own
  color schemes use it. The exact words are proposed separately for the
  maintainer's sign-off, and are not modeled on Starship's grammar, which is
  built to allow everything.

### Light and dark

- **Named terminal colors adapt on their own.** The terminal's own theme
  decides what "yellow" looks like on its background. A color scheme of
  only these works on both backgrounds.
- **Muted wants quieter hues**, likely 256-color or exact values, which do
  not adapt. A soft yellow that reads on black can vanish on white. So a
  muted color scheme works on one background, and needs a twin for the
  other.
- **Detecting the background is hard here.** The renderer's output goes to
  the harness, not to the terminal, so it probably cannot query the
  terminal's background. Possible aids: `COLORFGBG`, set by some terminals;
  Claude Code's own theme setting, which is outside the harness snapshot and
  so restricted by ADR-0004. None of this is tested.

## Shortening when space is tight

Open. The maintainer's concern: do not make up a rule early that later
leaves a composite that looks bad with no way to fix it.

Mechanisms weighed, none chosen:

| Mechanism | What it is | Note |
|---|---|---|
| Drop whole segments | The renderer drops from the end of the priority order. | Simplest. The glossary's *Priority order* already says this. |
| Drop segment parts first | Segment parts carry a drop order; `model.effort` goes before `model`. | Fits segment parts naturally. |
| Short and long forms | A segment offers a short form, `Opus` for `Opus 4.5 (high)`. | The renderer picks; the segment still sees nothing else. |
| Max width per segment | A cap, with the segment truncating itself to fit. | research-hud.md already caps the project at 16. |
| Whole-line cleanup | The renderer tidies the result: a last segment that ends cleanly. | Belongs to the renderer by the rule above. Separators are settled: between groups only. |

**Why waiting costs little.** Candidate B,
`Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ main*`, is about 45 columns, well
inside R2's 76. Shortening may rarely trigger in the MVP. Phase 2 use will
show which of these is needed before any is fixed in a record.

## What Starship and claude-hud do

Read from their source and documentation on 2026-12-17. Both are far more
configurable than Luma HUD means to be; this records what each does with
segments, segment parts, color and settings, and what Luma HUD takes or
leaves. Points marked *unverified* came from a summary of pages that were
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

**Taken:** inherited style classes, untrusted text, decoration that
vanishes with its segment part, style classes that name outcomes, one
settings table, per-segment-part caps, a small vocabulary for color scheme
entries. All recorded under *Agreed so far*.

**Left:**
- **Format strings.** Starship's way of making anything possible; the
  flexibility Luma HUD does not want.
- **Palettes of raw colors under style classes.** Style classes are already
  the one layer of indirection Luma HUD needs.
- **Element colors** such as claude-hud's `model: cyan`. They turn style
  classes into per-element color, which R19 rules out.
- **Flat setting names.** Part paths do better.
- **Dropping unknown keys silently.** Reported instead.

**Not yet decided:** whether every segment uses the same few setting keys,
as Starship's modules do. Too soon to say; start with a few.

## Open questions

1. Which two or three style classes to start with. Candidates: `warn`,
   `error`. `subtle` became dim emphasis; `highlight` was set aside.
2. How shortening works: which mechanisms above, and in what order.
3. Which color schemes ship, and their names: a named-colors scheme for
   both backgrounds, muted dark and muted light, or fewer.
4. Whether a color scheme can target a part path as well as a style class,
   the way CSS targets an id as well as a class. Not needed to start.
5. R19 reworded to allow shipped color schemes, and marked
   *(proposed)*: it had been unmarked, but was inferred, not stated by the
   maintainer.
6. The vocabulary for color scheme entries: the exact words, for the
   maintainer's sign-off.
7. Whether a segment is turned on by a flag of its own or by a list of
   segments.
8. How an unknown setting key is reported without breaking the composite.
9. Whether "Luma HUD is Powerline-style" holds: Powerline's segments return
   pieces with highlight groups mapped by a colorscheme. From memory, not
   checked.

## Dead ends

- **ADR-0010, withdrawn unreviewed.** An agent wrote it from
  little direction. It fixed one style per segment, exactly four styles
  (Plain, Identity, Warn, Alert), and segments blind to width with only
  whole-segment dropping. The maintainer rejected each as a rule made before
  it was understood. Kept from it: the renderer gathers, segments are pure,
  unknowns hide, crashes are contained.
- **Names weighed and rejected on 2026-12-17:**

  | Rejected | For | Why not |
  |---|---|---|
  | module | segment | Starship's word only; collides with Go modules. |
  | component | segment part | In React the component is the segment, not the piece it returns. |
  | span, field, token, slot, sub-segment | segment part | Tracing spans; snapshot fields; LLM tokens; a placeholder filled by others; implies nesting. |
  | path | part path | Too bare. |
  | role, style | style class | Role was a placeholder. Bare style is Starship's word for a color spec. |
  | palette, theme | color scheme | Palette means raw colors everywhere else. Theme suggests layout and fonts. |
  | appearance | a style class's look | Not needed once the name is style class: the look is just the color scheme's entry. |
  | background, color mode | color scheme | Folded in: a color scheme records its backgrounds, and full, muted and none are color schemes. |
  | layered style classes | one per segment part | Order-dependent merges for little gain. |
  | HUD, line, display, readout, frame | composite | HUD is the product and the persistent display; line implies one line; display is also a verb; readout and frame weighed, composite preferred. |

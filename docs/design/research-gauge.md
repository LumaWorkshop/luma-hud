# Gauge research

How Luma HUD draws a gauge: the run of glyphs that shows a percentage, such as
context used. This document explores every way to draw one, including the
dead ends, so the choice is made against evidence rather than taste.
**Draft, awaiting the maintainer's review.** Its Results table is filled by
rendering candidates in real terminals.

Terms are the [glossary](../glossary.md)'s. The gauge is the segment
`context.gauge`. When it shows is its segment group's to design, and which
segments a person sees is the presets' (ADR-0020). *Brought up to the pivot on
2026-12-18.*

## What a gauge must do

In order of importance.

1. **Width is the value.** A gauge at 40% is 40% filled by width and 60%
   empty by width. Every glyph in it occupies exactly one cell, and the eye
   must read the filled run and the empty run as the same kind of thing,
   differing only in fill. If 40% does not look like 40%, the gauge has
   failed, whatever else it does.
2. **No seam.** The boundary between filled and empty is a crisp edge, not a
   gap, a bump or a change of texture that reads as a third state.
3. **Countable.** The filled run should show how many cells it is, not merge
   into one bar. A texture in the filled glyph does this; a solid block does
   not. `▓▓░░░░` seems to count better than `███░░`, and that needs testing
   rather than assuming.
4. **Read at a glance.** The filled share is read in a fraction of a second
   without counting. Evidence in [research-hud.md](research-hud.md) says a bar
   is read at about 300 ms and a number is slower and less accurate for
   part-to-whole.
5. **Correct without color.** Under `NO_COLOR`, in a pipe, and for a reader
   who cannot see the hues, the gauge says the same thing. Color is a
   shortcut, never the message.
6. **Correct in a stock font.** Terminal.app with Menlo or SF Mono, no patched
   font (R4). Every glyph renders, at one cell, with no fallback font swapping
   in a different height or weight mid-gauge.
7. **Narrow.** A gauge shares its line with every other segment. Eight cells
   by default; a person can choose from 5 to 10 (proposal, P10).
8. **Resolution is not the job.** The gauge answers two questions: is it a
   lot or a little, and is it close to too much or far from it. The number
   beside it answers how much. So more steps than cells is a bonus at best,
   and a long gauge that lets a reader count off the percent is answering a
   question the number already answers. The field's tools tend to make the
   bar too long.

**What follows from 8:** the gauge shows lot-or-little; color carries
close-or-far. Context's warn and critical are set in tokens by model, not as
percentages, so the gauge does not need a cell break at each threshold, and
need not be long. The percent beside it is a separate segment, which a
person can turn off (proposal, P19).

## Vocabulary

| Word | Meaning |
| --- | --- |
| Cell | One character position in the terminal |
| Step | One distinguishable fill level the gauge can show |
| Filled, empty | The two runs; the filled run grows from the left |
| Boundary cell | The cell where filled meets empty, which may be partial |
| Texture | A glyph's internal pattern, such as the dots of `▓` |

## Mechanics that decide what is possible

**A partial cell can only be drawn from one side.** Unicode's block elements
have left-aligned bars in eighths, `▏ ▎ ▍ ▌ ▋ ▊ ▉ █`, but right-aligned bars
only at one eighth `▕` and one half `▐`. So a cell that is three-eighths
filled is `▍` with its right five-eighths blank. That blank is the gap that
shows: the empty run is textured `░` and the boundary cell's empty
part is not. **The only way to texture the rest of a partial cell is a
background color** on that cell, so any sub-cell gauge needs color to avoid
a seam, and must fall back to whole cells without it.

**Block and shade glyphs are East Asian Width "ambiguous".** U+2580 to U+259F,
which includes `█ ▓ ▒ ░` and the eighth bars, are class A in Unicode's
EastAsianWidth table. A terminal configured to treat ambiguous characters as
wide, common in CJK locales, renders each at two cells and the gauge is
twice as long as the renderer counted. Braille patterns, U+2800 to U+28FF,
are class N and always one cell. This is a real risk for requirement 1 on
some machines and should be checked, not assumed from memory.

**Shade glyphs render inconsistently.** `░ ▒ ▓` are drawn as dot or
checkerboard patterns whose density, alignment and even cell coverage vary
by font. Some fonts leave a hairline at the cell edge, which turns a run of
`░` into a dotted line with visible seams between cells. Others render `▓`
heavier than `█` in a different color. `▓▓░░░░` read well in one terminal
tried; that is one data point.

**Line gaps.** Some terminals add leading between rows, which does not
affect a one-line gauge, but a `█` run can show a thin horizontal break at
cell boundaries in fonts whose block glyph does not span the full advance
width. This is the same defect as the shade seam in another form.

**`NO_COLOR` is strict about color and silent about dimming.** The
convention at [no-color.org](https://no-color.org) says software that adds
ANSI color by default should check for `NO_COLOR` and, when it is present
and not empty, prevent "the addition of ANSI color". A muted shade is still
an ANSI color, so a quieter palette under `NO_COLOR` violates the convention
as written, and clig.dev, adopted in ADR-0006, follows it. Dim, bold and
underline are SGR intensity and style attributes, not colors; the convention
does not mention them.

So "muted" means two things with two answers. **Muted colors** are not
allowed under `NO_COLOR`, but are a reasonable default palette when color is
on: the design principles say to use color sparingly or not at all, and a
quiet yellow and red for the thresholds is in that spirit. **Dim without
color** is arguably permitted under `NO_COLOR`, and it is the mechanic the
aviation evidence favors: low-lighting routine information reduced the
clutter cost of a head-up display. Identity segments, project and branch,
are where dimming would earn its place.

Settled: under `NO_COLOR`, or the no-color scheme, the renderer emits no SGR
at all, because a pipe or a log has no use for dim either and the glyphs
already carry the state. Dim is part of the color scheme, not an exception
to it.

**Color is the only way to get sub-cell fidelity and no seam at once.**
Space characters with a background color are perfectly rectangular, tile
with no seam, and can be mixed with a partial-block glyph whose foreground
is the filled color and background the empty color. Under `NO_COLOR` the
whole technique vanishes, so it is a refinement on a glyph gauge, not a
replacement.

## Color: from modes to schemes

Color was first framed as three modes, full, muted and none, with muted the
default. That became color schemes (proposal, P34): no-color, dark, dark-dim,
light and light-dim, each setting the look of every style class for one kind
of background, with dim the quieter pair; a person can change each class's
color per scheme. What still holds from the modes:

- **`NO_COLOR` is supported strictly, because it is nearly free.** The gauge
  is correct without color (requirement 5), so honoring it is one check and
  no design cost. Few Claude Code users set it; it does not shape the design.
- **Only thresholds color anything.** The design principles ask for color
  used sparingly or not at all.
- **The gauge is the same glyphs in every scheme,** `▓` on `░`, with color
  laid over it, so it looks the same on screen, in a log and in a shared
  screenshot. Candidate 5, sub-cell with a colored boundary cell, would be an
  opt-in refinement, never a scheme-dependent default.
- **A hue-free scheme that keeps dim and bold,** for a reader who cannot
  tell hues apart but wants emphasis, waits for someone to ask.

## What other tools do for gauges

From the prior-art survey and the HUD research:

| Tool | Filled, empty | Cells | Notes |
| --- | --- | --- | --- |
| Claude Code's documentation example | `▓` `░` | 10 | |
| claude-hud | `█` `░` | 10 | Green, yellow, red at 70 and 85 |
| S1d18/claude-statusline | `█` `░` | 10 | |
| claude-stat | `█` `░` | 8 | In brackets |
| Demwunz cc-statusline | `▓` overhead, `█` conversation, `░` free | auto | Texture by category |
| Starship `claude_context` | `█` `▒` `░` | 5 | Its default `gauge_width` |
| claude-powerline | ten styles | varies | text, ball, bar, blocks, capped, dots, filled, geometric, line, squares |
| ccusage, ccstatusline | none by default | | Number only |

The field converged on `█` on `░` at 10 cells. Starship is the outlier at 5.
Only Demwunz and Claude Code's documentation example use `▓`.

## Increment breaks

Where a gauge of *n* whole cells changes from one fill to the next: at
100/*n* intervals. The last column says where the field's thresholds land
against those breaks: warning at 70 to 80, critical at 85 to 90.

| Cells | Breaks, percent | Band per cell | Where the thresholds fall |
| --- | --- | --- | --- |
| 4 | 25, 50, 75 | 25 | Warning sits inside the last cell; no break near 85 or 90. Too coarse. |
| 5 | 20, 40, 60, 80 | 20 | Warning at 80 is a break: four of five filled. Critical is inside the last cell. Reads as "last cell is the danger zone". |
| 6 | 16.7, 33.3, 50, 66.7, 83.3 | 16.7 | Warning near 66.7 or 83.3; critical near 83.3. Breaks do not land on round numbers, which matters only if someone reads the percent off the gauge, which requirement 8 says they should not. |
| 8 | 12.5, 25, 37.5, 50, 62.5, 75, 87.5 | 12.5 | Warning near 75; critical near 87.5. Both thresholds close to a break. First thought too long; **chosen for v0.1 on 2026-12-17**, once thresholds moved off the gauge's breaks: the smallest count that moves visibly between every point that matters on every window size (segment-groups/context_overview/research.md). |
| 10 | 10, 20, 30, 40, 50, 60, 70, 80, 90 | 10 | Every threshold is a break. That is the appeal of 10, and it buys resolution the number beside the gauge already provides. |
| 5 with eighth-block steps | every 2.5 | 2.5 | Thresholds land within one step of their value. Needs color to avoid the seam (candidate 5). |

**The gauge never shows 100 percent.** Context used is measured against the
auto-compact threshold, and the harness compacts when it is reached, so a
full gauge is a state that lasts an update at most. The last break is the
one that matters: at 80 for five cells, the moment the gauge turns full is
the moment to act, and the number beside it says how far into the last band
the session is.

**Where this leaves the count:** eight cells by default, chosen as the
smallest count that moves visibly between every point that matters on every
window size; a person can choose from 5 to 10 (proposal, P10). Context's
thresholds are set in tokens by model, so the breaks no longer need to line
up with them; color carries the threshold.

## Candidates

Each rendered at 42% in 5 cells and 10 cells. Steps is how many distinct
levels the gauge can show at that width.

| # | Candidate | 5 cells at 42% | 10 cells at 42% | Steps (5 / 10) | Width fidelity | Seam | Countable | Without color | Font risk | Ambiguous width |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | Shade on shade, `▓` / `░` | `▓▓░░░` | `▓▓▓▓░░░░░░` | 5 / 10 | Whole cells only | Texture change | Yes, both runs | Yes | Medium: shade rendering varies | Yes |
| 2 | Solid on shade, `█` / `░` | `██░░░` | `████░░░░░░` | 5 / 10 | Whole cells only | Texture change | No: solid run merges | Yes | Medium | Yes |
| 3 | Solid on blank, `█` / ` ` with a frame | `[██   ]` | `[████      ]` | 5 / 10 | Whole cells only | Crisp | No | Yes | Low | Yes for `█` |
| 4 | Eighth blocks, left-aligned, `▏…█` / `░` | `██▏░░` | `████▏░░░░░` | 40 / 80 | Sub-cell | **Gap** in the boundary cell unless background-colored | No | Degrades to 1 or 2 | Medium | Yes |
| 5 | Eighth blocks with background color | `██▏░░` with the boundary cell's blank filled by the empty color | same | 40 / 80 | Sub-cell | Crisp | No | Falls back to 1 or 2 | Medium | Yes |
| 6 | Half blocks, `█ ▌` / `░` | `██░░░` (42% rounds to 2.0) | `████░░░░░░` | 10 / 20 | Half-cell | Smaller gap, same problem as 4 | No | Degrades | Medium | Yes |
| 7 | Braille columns, `⡀ ⣀ ⣄ ⣤ ⣦ ⣶ ⣷ ⣿` / `⠀` or `⣀` | `⣿⣿⡀⠀⠀` | `⣿⣿⣿⣿⡀⠀⠀⠀⠀⠀` | 40 / 80 | Sub-cell, in 2 columns per cell | Depends on the empty glyph | **Yes**: dot texture in every cell | Yes | Medium: braille spacing varies, some fonts fall back | **No** |
| 8 | Braille filled on braille empty, `⣿` / `⣀` | `⣿⣿⣀⣀⣀` | `⣿⣿⣿⣿⣀⣀⣀⣀⣀⣀` | 5 / 10 | Whole cells | Crisp: same glyph family | Yes | Yes | Medium | No |
| 9 | Squares, `■` / `□` | `■■□□□` | `■■■■□□□□□□` | 5 / 10 | Whole cells, but glyphs are narrower than the cell | Crisp but with inter-cell gaps | Yes | Yes | Low | Yes |
| 10 | Circles, `●` / `○` | `●●○○○` | `●●●●○○○○○○` | 5 / 10 | Poor: round glyphs read as counts, not width | n/a | Yes | Yes | Low | Yes |
| 11 | Quarter circle, one cell, `○ ◔ ◑ ◕ ●` | `◑` | n/a | 5 / n/a | None: no width | n/a | n/a | Yes | Low | Yes |
| 12 | Lower blocks, one cell, `▁ ▂ ▃ ▄ ▅ ▆ ▇ █` | `▃` | n/a | 8 / n/a | None: height, not width | n/a | n/a | Yes | Low | Yes |
| 13 | Background-colored spaces only | `  ` colored | `    ` colored | 5 / 10, or sub-cell with 5 | Sub-cell possible | Crisp | No | **Invisible** | None | No |
| 14 | ASCII, `#` / `-` or `=` / ` ` in a frame | `[##---]` | `[####------]` | 5 / 10 | Whole cells, glyphs narrower than cell | Crisp | Yes | Yes | None | No |
| 15 | Number only, `42%` | `42%` | n/a | 100 | None | n/a | n/a | Yes | None | No |

### Notes on each, including the dead ends

**1, shade on shade.** Both runs are textured, so the
filled run is countable and the two runs read as the same kind of thing.
The texture change at the boundary is the seam, but because both sides have
texture it reads as a change of density, not a gap. Its risks are rendering:
shade glyphs vary by font, and they are ambiguous-width. Still the baseline
every other candidate has to beat.

**2, solid on shade.** The field's convention and what the first guess in
research-hud.md used. Observed: the solid run merges into one bar and
loses the cell count. The evidence on glanceability says
the bar's length is what is read, so merging may not hurt the glance, but
it hurts the second look. Keep as the main rival to 1.

**3, solid in a frame.** Brackets give the gauge a fixed extent so the empty
run can be blank. Crisp, cheap, and the frame costs two columns. The solid
run still merges. Worth a look because the frame answers "out of what",
which Few's bullet-graph argument says a gauge otherwise lacks.

**4, eighth blocks without color.** A dead end as drawn. The boundary cell
is left-aligned and its right side is blank, so a textured empty run makes
the blank read as a hole. With a blank empty run, as in 3, the gap
disappears, so **4 inside a frame** is a live variant: `[██▏  ]`.

**5, eighth blocks with background color.** The only way to get sub-cell
width fidelity and no seam. The boundary cell is drawn as the partial glyph
in the filled color over a background in the empty color, and the empty run
is spaces on the same background, or `░` in the empty color. Under
`NO_COLOR` it falls back to 1 or 2. This is a refinement for people with
color, not a default.

**6, half blocks.** Same mechanics as 4 with less to gain. Dead end on its
own; subsumed by 4 and 5.

**7 and 8, braille.** The interesting outsider. Each braille cell is a 2 by 4
dot grid, so a column-by-column fill gives eight levels per cell, every cell
has dot texture, filled and empty are the same glyph family, and the block
is never ambiguous-width. The filled run is countable because the dots
show cell boundaries. Risks: braille glyph spacing varies by font, some
fonts render the dots small enough that `⣿` looks grey rather than filled,
and a few monospace fonts lack the block and fall back. The empty glyph
matters: `⠀` (U+2800, blank braille) is invisible, so the gauge needs a frame
or a visible empty such as `⣀`. 8 is the whole-cell form and the safer
first test; 7 adds sub-cell steps.

**9 and 10, squares and circles.** Glyphs that do not fill the cell leave
gaps between every cell, so the gauge reads as a row of items to count,
not a width. Fine for a count of five things, wrong for a percentage.
Dead end for this purpose.

**11 and 12, one-cell gauges.** No width at all, so they fail requirement 1
by construction. Recorded because they are the most compact thing possible,
one column, and could serve a *different* job: a single-cell indicator for
a value that only needs three or four levels, such as a usage window's
severity, where the number beside it carries the value.

**13, color only.** Perfectly rectangular, no seam, sub-cell fidelity, and
invisible without color. A dead end as a gauge; the technique is what makes
5 work.

**14, ASCII.** Renders everywhere, including a plain-text log. Glyphs are
narrower than the cell so the runs look dotted, and `#` against `-` has a
seam of a different kind: height. Keep as the fallback of last resort and
for pipes, never as the default.

**15, number only.** Exact and the slowest to read for part-to-whole. The
gauge exists because of this; the number sits beside it.

## What to test

Render every live candidate at 0%, 12%, 25%, 42%, 50%, 75%, 88%, 100%, in
5 and 6 and 10 cells, in each terminal and font below, and photograph or
screenshot them. Judge against the eight requirements, in order.

| Terminal | Fonts |
| --- | --- |
| Terminal.app | Menlo, SF Mono |
| iTerm2 | Menlo, JetBrains Mono |
| Ghostty | JetBrains Mono, default |
| VS Code terminal | default, Fira Code |
| Windows Terminal | Cascadia Mono |
| tmux inside any of the above | as the host |

Also: one terminal with ambiguous width set to wide, to see which candidates
double.

No code is needed to run this. Printing the candidates in a reply, or with
`printf` for the colored candidate, is enough, because what is being judged
is how the terminal draws the glyphs. The maintainer has ruled out building
a demo command for it.

Live candidates for the test: 1, 2, 3, 4-in-a-frame, 5, 7, 8. First pass done
in one terminal on 2026-12-17; see Results. 1 leads, 2 second. Dead ends not
tested: 6, 9, 10, 13, 15. Held for another job: 11, 12, 14.

## Open questions

- What the muted hues are, exactly, on dark and light terminal
  backgrounds. They belong to the dark-dim and light-dim color schemes
  (proposal, P34), in v0.7.
- Is countability worth a texture, or does the glance only read length? The
  evidence on bars measured length. Experience with textured gauges suggests
  texture helps the second look. Test both.
- Does a frame earn its two columns by answering "out of what"?
- Should the gauge carry the threshold marks, making it a bullet graph, or
  does color at the threshold do that job?
- Does braille read as a gauge to someone who has never seen it used as one?
- How common is ambiguous-width-as-wide among likely users, and does Luma HUD
  need to detect it?

## Results

One row per candidate per terminal and font, as they are rendered.

| Candidate | Terminal, font | Width fidelity | Seam | Countable | Glance | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| 1, `▓` on `░` | A terminal on macOS, 2026-12-17, font to record | Good | Acceptable: a density change, not a gap | Yes | Good | **Best of the set**, rendered in a Claude Code reply at 5 and 10 cells |
| 2, `█` on `░` | same | Good | Acceptable | Weaker: the solid run merges | Good | Close second |
| 3, `█` in a frame | same | Good | Crisp | No | Not preferred | |
| 4, eighths in a frame | same | Sub-cell | Crisp | No | Not preferred | Without the frame the boundary cell shows a gap against `░` |
| 7, braille half cells | same | Good | Depends on the empty glyph | Yes | Not preferred | |
| 8, braille whole cells | same | Good | Crisp | Yes | Not preferred | |

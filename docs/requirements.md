# Requirements

What has to be true for Luma HUD to have done its job, without choosing how.
Designs are judged against these; when a design shows one is wrong, change it
here first.

Terms are the [glossary](glossary.md)'s.

Priority: **Must**, **Should**, **Later**. Requirements marked *(proposed)* were
inferred rather than stated by the maintainer, and await the maintainer's
review. Numbers in checks marked *(proposed threshold)* are starting points.

## At a glance

| # | Requirement | Priority | Check |
|---|---|---|---|
| R1 | The slim view is one line. One line is always preferred; two is acceptable but not ideal, and never more. | Must | A full day's sessions: the status line is never taller than two rows unless a full view was summoned. |
| R2 | The line fits the terminal it's in, using the width the harness gives (`COLUMNS`). Branch takes the room left, cut by the middle; anything else too long is left to the harness, which cuts the end with `…`. A harness that does not cut long lines gets the same cut from Luma HUD, decided when that harness is added. *Stated by the maintainer, replacing an inferred 76 columns in an 80-column terminal.* | Must | Tested at 60, 80 and 120 columns: branch never takes more than `COLUMNS` minus 4 minus what comes before it, nor more than 50. |
| R3 | The line is readable without interpretation: a person recognises the state in a glance. | Must | Show the line to someone who has not seen Luma HUD for two seconds; they say which model is in use and whether context is a concern. |
| R4 | No special font and no emoji are needed. *(proposed)* | Must | The line renders correctly in Terminal.app with a stock monospace font. |
| R5 | Color is sparing and optional. *(proposed)* | Must | Color appears only where a threshold table says so; `NO_COLOR` set gives the same information with no escape codes. |
| R6 | Empty or unknown values leave no placeholder. | Should | An API-key session shows no usage-window segment and no gap where it would be. |

## Fast and reliable

| # | Requirement | Priority | Check |
|---|---|---|---|
| R7 | The line updates without a noticeable delay, and a render is never cancelled before it shows. | Must | With `slim.core` shown, 95 of 100 renders finish in under 50 ms, and every render in under 150 ms. *(proposed threshold: recommended by an agent and accepted to move on, not measured.)* How the numbers were reached: Claude Code cancels a render still running when the next update arrives, which can be as soon as its 300 ms debounce allows, so 300 ms is the hard limit; a delay of about 100 ms is the common threshold for noticing one (Nielsen; Card, Moran and Newell). Each was halved to leave room for a busy machine, several sessions at once, or a slow disk. Halving is a rule of thumb, not a calculation: 200 or 250 for the ceiling would be as defensible. To replace with data: render times and gaps between updates from debug mode, under load and in a large repository. |
| R8 | Every collection has a deadline, and a missed deadline costs only that segment. *(proposed)* | Must | If `git` were replaced by a script that sleeps 5 s, the line still renders in time, without the Git segment. |
| R9 | The renderer never leaves the status line blank. *(proposed)* | Must | Malformed JSON, an empty harness snapshot and a missing field each still print at least the model name, and exit 0. |
| R10 | Nothing on the render path uses the network directly. *(proposed)* | Must | No connection is opened during 100 renders. |
| R11 | Many sessions at once do not slow each other. *(proposed)* | Should | 20 sessions updating together: no render exceeds twice its solo time. |
| R12 | Luma HUD keeps almost no state of its own. What it caches is small, keyed by session, and removed when stale. *(proposed)* | Should | After a day's sessions, Luma HUD's cache directory holds only files for sessions that are still open, none over a few kilobytes. |
| R13 | Luma HUD installs as one executable with no runtime to install. | Must | On a clean machine, one download and one settings entry give a working HUD. |

## Trustworthy

| # | Requirement | Priority | Check |
|---|---|---|---|
| R14 | Facts and estimates look different. Where the harness supplies a value, Luma HUD shows the harness's. *(proposed)* | Must | Session cost is the harness's figure wherever `cost.total_cost_usd` is present; an estimate, when one is ever shown, is marked. |
| R15 | Unknown is shown as unknown, or hidden, never guessed. *(proposed)* | Must | Before the first response, context used is hidden or shown as unknown, not as 0%. |
| R16 | Every percentage Luma HUD shows is the harness's own figure, with the harness's meaning. Luma HUD never recomputes a percentage the harness already reports. | Must | Context used equals the harness's `used_percentage`, including its measurement against the auto-compact threshold; each usage window equals the harness's `used_percentage` for that window. |
| R17 | Nothing sensitive leaves the machine or appears in the HUD. *(proposed)* | Must | No token, path outside the project, or account identifier is printed by default. |

## A few good choices

| # | Requirement | Priority | Check |
|---|---|---|---|
| R18 | `slim.core` works with no configuration and is the right answer for most people. | Must | A new user changes nothing in the first week. *(proposed check)* |
| R19 | Every choice is a segment or segment part on or off, a threshold, a width cap, the separator, the default views, how far color reaches, or the color scheme. Luma HUD ships its color schemes and its views. No user-defined color schemes, layouts or per-element colors in the MVP. *(proposed)* | Must | Every setting is one of the kinds listed, and each has a description. *The check stated by the maintainer, 2026-12-17, replacing "the settings reference fits on one screen": a nice thing to have, not a requirement.* |
| R20 | Luma HUD offers few choices, each a best practice, rather than everything the catalog holds. | Must | Each segment offered cites the decision it informs, per the vision's information value test. |
| R21 | Someone who already uses Starship's Claude Code mode has a reason to switch. *(proposed)* | Should | Luma HUD shows at least one segment, in `slim.core`, that Starship's three Claude modules do not. Or Luma HUD makes using best practices easier and more streamlined than it's prior art. |

## Understanding more, briefly

| # | Requirement | Priority | Check |
|---|---|---|---|
| R22 | A person can expand the HUD to see more, and collapse it back to the slim view. | Should | Summon a full view; it shows within the next update. Dismiss it; the slim view is back within the next update. |
| R34 | A person can tab between full views that show different things, such as `git`, `context`, `cost` or `agents`. *(proposed)* | Should | Tab; the next update shows the next full view, and it stays until tabbed again or dismissed. |
| R35 | The full view can close on its own after a period, so a person never has to remember to collapse it. *(proposed)* | Later | With a period set, the line is back within the next update after it ends, with no second command. Whether this is wanted is open. |
| R23 | Expanding is possible from inside the harness without leaving the prompt. *(proposed)* | Should | A slash command or skill summons the full view. |
| R24 | The full view is where occasional detail lives, so the line stays spare. *(proposed)* | Should | No segment is added to the line that the information value test says is valuable only occasionally. |

## Making the user better

| # | Requirement | Priority | Check |
|---|---|---|---|
| R25 | The HUD shows signals that change the next decision: when to compact, when to delegate, when a cheaper model or lower effort would do. | Must | Each segment in `slim.core` names the decision it informs. |
| R26 | At a threshold, the HUD can say what to do, briefly. *(proposed)* | Should | Context past its warning threshold shows a one-word hint, such as `compact?`, not only a color. |
| R27 | A person can see whether they are spending fewer tokens and delegating more over time. | Later | The full view shows a trend across sessions for tokens per task and work handed to agents. |
| R28 | Luma HUD never gamifies a metric that does not correlate with a better outcome. | Must | No streaks, scores or badges. |

## Scope

| # | Requirement | Priority | Check |
|---|---|---|---|
| R29 | Claude Code is the first harness, not the only one. Luma HUD is meant for any agent harness a person works in. | Must | — |
| R36 | A second harness is supported, chosen by what people use, so that the model of a session and the segments are proven to be Luma HUD's rather than Claude Code's. *(proposed)* | Later | `slim.core` renders for a second harness with no change to the segments, only a new source for the normalized snapshot. |
| R30 | Works on macOS and Linux. | Must | — |
| R31 | Works on Windows. *(proposed)* | Should | — |
| R32 | Nothing in the first release rules out another harness: a choice that only works for Claude Code is made knowingly and kept behind the normalized snapshot. | Must | Each design choice names what it would be for another runtime, or why that's not known yet. |
| R33 | Luma HUD renders what it is given and reads what it must. It does not reconstruct what the harness already reports. *(proposed)* | Must | The first release parses no transcript and keeps no running totals of its own. |

## Open questions

- **What is the render budget?** R7's 50 ms is a guess. claude-stat publishes
  5–20 ms for a Node script; a Go binary should do better, and the number
  should come from measurement.
- **Do usage windows belong in `slim.core`?** They are absent for API-key
  accounts, so the default line would differ by account type.
- **What summons the full view?** A companion command writing a state
  file is the leading idea.
- **Should the full view close on its own?** R35 says it would be nice;
  whether it is a requirement is not yet known.
- **Should Luma HUD build on Starship rather than beside it?** Starship
  renders a Claude Code line today and can run a command per segment, so
  Luma HUD could supply segments to a Starship profile instead of rendering
  its own line. For: a mature renderer and threshold tables for free, and a
  path for Starship users (R21). Against: a dependency to install and track,
  which strains R13, and layout decisions made in Starship's config rather
  than Luma HUD's. Not decided either way; nothing in the first release
  should rule it out.
- **Is a Git segment in `slim.core`?** It is the one candidate for `slim.core`
  that needs collection, and so the one that can miss a deadline.

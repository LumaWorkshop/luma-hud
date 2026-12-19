# Settings research

What v0.3's settings are, how `hud set`, `unset` and `settings` behave,
and what happens when a file is wrong. **Every question is agreed**, S1 to
S11, with the maintainer on 2026-12-17 and 2026-12-18, and v0.3 shipped
them. v0.4 changes several keys with the pivot, and does not carry v0.3's over
(*Decided since*); where a section here is affected, it
says so. *Brought up to the pivot on 2026-12-18.*

Already settled elsewhere, and not reopened here:

| Settled | Where |
|---|---|
| Where the files live, the six layers and their order, read on every run | [ADR-0008](../decisions/ADR-0008-where-configuration-lives.md), [policy](../policy/configuration-precedence.md) |
| One verb sets any setting by the key written in the file; `unset` returns it to the default; `settings` lists them with their files | [research-cli.md](research-cli.md), *Settings* |
| What a person controls: what matters and how much room it takes; a few display choices; never a layout, a condition or a per-segment color | [requirements.md](../requirements.md), R19 |
| One settings table in code: key, default, check, description; unknown keys reported | [research-segment.md](research-segment.md) |
| Settings apply everywhere, not per view; the preferred line max is one setting | [ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md) |

Terms are the [glossary](../glossary.md)'s. "Key" means a setting's dotted
name, such as `branch.cap`, as written in the file and typed after
`hud set`.

## The goal

A person changes what they see by typing one command, or by editing one
small file, and the next update shows it. Every setting is one of R19's
kinds and has a description (R19's check). A short list is nice to have,
not a requirement. A mistake in a file never blanks the status
line (R9); it says where the mistake is.

## The questions

| # | Status | Question | Answer |
|---|---|---|---|
| S1 | Agreed | Which settings v0.3 offers | The 15 keys below |
| S2 | Agreed | How a segment or segment part is turned off | `disabled = true` on its own key |
| S3 | Agreed | Which layers v0.3 reads | Built-in defaults and your `config.toml` only; the project file later, with its override |
| S4 | Agreed | The `LUMA_HUD_STYLE_REACH` variable | Retired, replaced by `style.reach` |
| S5 | Agreed | How `hud set` edits a file someone also edits by hand | Change only the key's line, or add one; never rewrite the file |
| S6 | Agreed | What `set` does with a bad key or value | Refuses, exit 2, with the nearest keys or the allowed values |
| S7 | Agreed | What `render` does with a bad file or value | Ignores what is bad, uses the default, records why for `doctor` |
| S8 | Agreed | How values are written | As a person says them: `500MB`, `4h`, `10%` |
| S9 | Agreed | What `hud settings` prints | Every setting, one line each, with where it came from |
| S10 | Agreed | A muted color scheme in v0.3 | The key now, with `default` and `none`; the muted pair gets its own proposal |
| S11 | Agreed | Where per-model numbers live, and how they are overridden | In code, not TOML; an override in `config.toml` as `[models.<name>]`, the name the model's id normalized |

Each is below, with what it looks like.

## S1. The settings v0.3 offers

**Agreed with the maintainer on 2026-12-18.**

The release plan lists thresholds, the separator, the branch cap, the
log's total size, segment parts on or off, a muted color scheme and
`slim.minimal`. As keys:

| Key | Default | Allowed | Why someone changes it |
|---|---|---|---|
| `slim.default` | `slim.core` | `slim.core`, `slim.minimal` | A narrow pane. In v0.4 the starting point, a view or a preset, replaces it. |
| `context.thresholds.warn_tokens` | `128000` | 1,000 or more | Yellow sooner or later for a model the model table does not know; see S11 |
| `context.thresholds.wrap_up_tokens` | `40000` | 0 or more | Red sooner or later before compaction |
| `context.thresholds.wrap_up_share` | `10%` | 0% to 50% | The same, as a share of the window |
| `five_hour.pace.critical_margin` | `5` | 0 to 50 points | `critical` sooner or later on the five-hour window |
| `layout.separator.default` | `\|` | Any text, at most 3 columns | Taste: `│`, `·`, ` ` |
| `branch.cap` | `50` | 8 or more | Long branch names wanted whole, or kept short |
| `style.reach` | `value` | `value`, `segment` | Color the whole segment, not only its value |
| `style.scheme` | `default` | `default`, `none`, and `muted` if S10 says so | Quieter color, or none |
| `log.max_size` | `100MB` | 10MB or more | Longer debug sessions |
| `debug.for` | `1h` | 1m or more | A longer default for `hud debug on` |
| `model.effort.disabled` | `false` | `true`, `false` | Effort not wanted |
| `context.gauge.disabled` | `false` | `true`, `false` | The percent alone |
| `five_hour.disabled` | `false` | `true`, `false` | The five-hour window not wanted |
| `branch.disabled` | `false` | `true`, `false` | Branch not wanted |

15 keys, each one someone has a reason to change, as the last column
says.

**Left out on purpose, for now:**

| Not offered | Why |
|---|---|
| The pace tolerance curve | Five numbers that only make sense together; real use should tune the built-in curve first. Pace with memory, in v0.8, may replace it. |
| Context `compact_buffer`, the gauge's cell count, the Git deadline | Facts about the harness or the code, not preferences. |
| `cost.disabled` | Cost shows only on API-key accounts, in the five-hour window's place. Offered if someone asks. |
| Per-view settings | Settings apply everywhere, not per view (ADR-0018). |

## S2. Turning a segment or segment part off

**Agreed with the maintainer on 2026-12-17: `disabled`.**

```toml
[branch]
disabled = true
```

```
hud set branch.disabled true      branch never shows
hud unset branch.disabled         back to the default
```

Everything is on unless disabled. Most people leave the line as it is, or
turn one thing off, so the setting names the exception. `disabled = true`
is a promise: it never shows. Left unset, it promises nothing: when it
shows is still decided elsewhere, as `slim.minimal` does with the five-hour
window.

*From v0.4, each segment shows never, always or auto (ADR-0017),
which replaces `disabled` on segments: `show = "never"`; v0.3's keys are not
translated.
The reasoning above, naming the exception rather than the usual case,
carries into never.* A
disabled segment is never called, so disabling branch also means Git is
not run. Starship uses the same word, `disabled = true`, for the same
switch.

TOML cannot make one key both a value and a table, so `branch = false`
cannot sit beside `branch.cap = 50`; the switch needs a key of its own.
The research in [research-segment.md](research-segment.md) sketched
`percent = false` under `[context]`; this is that, made safe for parts
that gain settings of their own, and turned to name the exception.

**Weighed:**

| Shape or word | Why not |
|---|---|
| `show = true`, on by default | Claims it will show, but `slim.minimal` hides the five-hour window on pace while `show` is true |
| `visible`, `enabled`, `allowed`, `allow`, `included`, `can_show` | Positive words, so the setting is written to say "on", the usual case; and most claim more than "may show" |
| `display = auto \| never` | Room for `always` later, but a word to learn for each value |
| `hide = true` | Close; less familiar than `disabled`, and the glossary already uses "hide" for a segment hiding itself |
| `remove = true`, `omit`, `off` | `remove` sounds like a one-off act; `omit` is a less everyday word; `off = true` reads oddly |
| A list, `hide = ["branch", "model.effort"]` | `set` would need list editing |
| A table of switches, `[show]` `branch = false` | The switch sits apart from the segment's other settings |

**If everything is turned off,** the line would be blank, which R9
forbids. Settled: the model is required, always shown (proposal, P5).

## S3. The layers v0.3 reads

ADR-0008 gives six layers. The catch with shipping the project file
without its override: your `config.toml` is layer 2 and the project's
`[defaults]` is layer 3, so in a project that suggests `branch.cap = 30`,
your `hud set branch.cap 60` does nothing there. Overriding it needs
layer 4, `projects/<id>.toml`, which needs the project's `id`.

| | Layers | `hud set` | Cost |
|---|---|---|---|
| **A. Yours only** (agreed) | 1 defaults, 2 `config.toml` | Writes `config.toml` | The least. The project file and `--project` come later, together with layer 4 |
| B. Yours and the project's suggestions | 1, 2, 3 | Adds `--project` | A setting of yours that a project silently beats, with no way around it |
| C. All of ADR-0008 | 1 to 6 | Adds `--project`, and a flag for "mine, this project" | Project ids, `[require]`, and a flag to name; most of it unasked for |

**Agreed with the maintainer on 2026-12-17: A.** A status line is personal far more often than it is a project's,
and no one has yet asked for a project to suggest one. `config.Resolve`
stays the one place layers are read, so the rest slot in later
(ADR-0008). `--project` stays in research-cli.md for that later release.

## S4. `LUMA_HUD_STYLE_REACH`

**Agreed with the maintainer on 2026-12-18: A.**

v0.1 read `style.reach` from the environment "until settings files in
v0.3". The variable would sit in Claude Code's settings entry, the
persistent switch hidden in another tool's file that
[configuration-precedence](../policy/configuration-precedence.md) warns
against, and that debug mode avoided for the same reason.

| | |
|---|---|
| **A. Retire it** (agreed) | `style.reach` in `config.toml` replaces it. The release notes say so, with the command: `hud set style.reach segment`. |
| B. Keep it as layer 6 | Two ways to do one thing; the variable beats the file, silently. |

## S5. How `hud set` edits the file

A person may edit `config.toml` by hand, with comments and their own
order. Go's common TOML libraries read and write values; as far as known,
none round-trips comments and layout. To check when choosing the library.

| | Keeps comments and order | Cost |
|---|---|---|
| A. Read, change, write the whole file | No: comments lost, keys reordered | Simplest code |
| **B. Change only the key's line** (agreed) | Yes | About 100 lines: find the key's line, replace its value; or add it under its table, adding the table at the end if missing. `unset` removes the line. |
| C. Never edit; print what to add | Yes | A settings command that does not set |

**Agreed with the maintainer on 2026-12-18: B.** When the key is written in a form B cannot edit safely, such as
inside an inline table `branch = { cap = 30 }`, `set` refuses and says
which line to change by hand. Written whole to a temporary file, then
renamed, as `state.json` is. A missing file is created, with its folder;
the file is never created by `render`.

## S6. `hud set` and `unset`: what they print

**Agreed with the maintainer on 2026-12-18.**

Following [output-patterns](../policy/output-patterns.md). A report goes
to standard error; the verb leads.

**Something changed:**

```
$ hud set branch.cap 30
set  branch.cap = 30
  ~/.config/luma/luma-hud/config.toml
  was 50, the default
```

**Nothing to do,** exit 0, the same shape:

```
$ hud set branch.cap 30
set  branch.cap = 30
  ~/.config/luma/luma-hud/config.toml
  already 30
```

**Unset:**

```
$ hud unset branch.cap
unset  branch.cap
  ~/.config/luma/luma-hud/config.toml
  now 50, the default
```

**An unknown key,** a refusal:

```
$ hud set brnach.cap 30
No setting is called brnach.cap

Did you mean:
  hud set branch.cap 30

See every setting with:
  hud settings
```

**A bad value,** a refusal that names what is allowed:

```
$ hud set style.reach all
style.reach cannot be all
  allowed: value, segment
```

Exit codes: a bad key or value is a usage failure, fixed by changing the
command, so it exits 2, as a bad flag does. A file `set` cannot edit
safely (S5) is a refusal, exit 1.

| | Agreed | Other |
|---|---|---|
| Bad key or value | **2, usage** | 1, refused |
| Value printed back | **Normalized**: `500MB` typed `500mb` prints `500MB` | As typed |

## S7. `render` and a bad file

`render` must always print a line (R9). What it does with each mistake:

| Mistake | `render` | `doctor` |
|---|---|---|
| The file is not valid TOML | Every setting at its default | `[problem]  settings  config.toml line 4: expected "="` |
| One value is out of range or the wrong type | That setting at its default; the rest as written | `[problem]  settings  branch.cap = 3: must be 8 or more` |
| An unknown key | Ignored | `[warning]  settings  unknown key brnach.cap` with the nearest key |
| The file cannot be read | Every setting at its default | `[problem]` with the reason |

`render` records the problem in `last-failure`, as it does for an
unreadable harness snapshot, so `doctor` can explain it. The line itself
never shows a settings error: a settings mistake is not worth a status
line, and the default is a working line.

**Agreed with the maintainer on 2026-12-18:** as above. The other way, showing `[Error] run: luma-hud doctor`
for a bad file, is louder and would be seen sooner, at the cost of the
whole line for one typo.

## S8. How values are written

**Agreed with the maintainer on 2026-12-18.**

The same forms everywhere: in the file, after `hud set`, and in
`hud settings`.

| Kind | Written | Not |
|---|---|---|
| Size | `100MB`, `1GB` | `104857600` |
| Duration | `1h`, `30m`, `2d`, as `hud debug on --for` takes | `3600` |
| Share | `10%` | `0.1` |
| Tokens | `128000`, and `128_000` in the file, as TOML allows | `128K` |
| Switch | `true`, `false` | `on`, `yes` |

In the file, a size, duration or share is a string, `log.max_size =
"500MB"`; a number or a switch is bare. Agreed 2026-12-18: tokens as plain numbers,
since `128K` invites asking whether K is 1,000 or 1,024.

## S9. `hud settings`

**Agreed with the maintainer on 2026-12-18.**

Data, so standard output, one setting per line
([style guide](../policy/command-line-style-guide.md), *many things, one
line each*):

```
$ hud settings
SETTING                                VALUE         FROM
slim.default                           slim.minimal  config.toml
context.thresholds.warn_tokens         128000        default
context.thresholds.wrap_up_tokens      40000         default
context.thresholds.wrap_up_share       10%           default
five_hour.pace.critical_margin         5             default
layout.separator.default               │             config.toml
branch.cap                             50            default
style.reach                            value         default
style.scheme                           default       default
log.max_size                           100MB         default
debug.for                              1h            default
model.effort.disabled                  false         default
context.gauge.disabled                 false         default
five_hour.disabled                     false         default
branch.disabled                        false         default

Your settings are in ~/.config/luma/luma-hud/config.toml
```

64 columns. Defaults dim on a terminal, so what was changed stands out.
The file's path is said once, at the end, so the column stays short.

| | Agreed | Other |
|---|---|---|
| Which settings | **Every one**, so it is the one place to look | Only those changed; `--all` for every one |
| What each means | `hud help settings`, a page of descriptions from the settings table | A fourth column, which would pass 120 columns |
| Machine-readable | `--json`, later, when something needs it | Now |

## S10. A muted color scheme

**Agreed with the maintainer on 2026-12-18: A.**

The release plan put a muted color scheme in v0.3. A muted scheme works
on one background only ([research-segment.md](research-segment.md)), so
it is a pair, and its colors need trying in real terminals before they are
written down. *Since 2026-12-18 the pair is the dim schemes, `dark-dim` and
`light-dim`, among five (proposal, P34), in v0.7.*

| | |
|---|---|
| **A. The key now, the scheme proposed separately** (agreed) | `style.scheme` ships with `default` and `none`. The muted pair is proposed with sample colors, tried, and added to v0.3 if agreed. |
| B. The muted pair in this research | Colors picked without trying them |
| C. Muted after v0.3 | `style.scheme` ships with `default` and `none` only |

`none` is no color, as `NO_COLOR` gives, for someone who wants it always.

## S11. Per-model numbers: data, and the rare override

**Agreed with the maintainer on 2026-12-17:** the numbers that differ by
model are data Luma HUD ships, and data does not live in TOML. They live
in code. People can override them in `config.toml`, but almost never
will; TOML is for a one-off override, never for the data itself.

| | Who edits it | Where | Format |
|---|---|---|---|
| **The model table:** each model's measured numbers, each citing its source | Maintainers, when a model ships or new data appears | `internal/config/models.go` | Go: checked when it builds, tested, one place |
| **An override** | A person, rarely | Their `config.toml` | TOML |

```go
// internal/config/models.go, roughly
var models = []Model{
	// Context Arena MRCR, Opus 5: a tenth below its short-context score at 128K.
	{Name: "claude-opus", WarnTokens: 128_000},
	// The same source, Sonnet 5: from 32K.
	{Name: "claude-sonnet", WarnTokens: 32_000},
}
```

Adding a model is one entry and a test. A data file, TOML or JSON, would
pay only if people outside the code edited it or Luma HUD fetched it, and
neither holds: `render` never uses the network (ADR-0015), and model data
changes with releases. A file of overrides of its own was weighed and set
aside: a second place to look, a new home ADR-0008 does not give, for
something rarely used.

**The override's shape. Agreed with the maintainer on 2026-12-17:** a
block per model, holding the same keys as everywhere else.

```toml
[context.thresholds]
warn_tokens = 128000             # any model nobody knows

[models.claude-sonnet]
context.thresholds.warn_tokens = 40000

[models.gpt-5]
context.thresholds.warn_tokens = 100000
```

```
hud set models.claude-sonnet.context.thresholds.warn_tokens 40000
```

One rule: put `models.<name>.` in front of a setting to change it for
that model. A setting may take it only if the settings table marks it
per-model; today that is `context.thresholds.warn_tokens` alone. A new
model needs no new key, and a new per-model setting needs only the mark.

**A model's name is its id, normalized** (agreed). Model ids are not
consistent: Anthropic's own come in three orders, clouds and gateways add
prefixes and suffixes, and other vendors put dots in versions, which TOML
reads as nesting. So the name is made from the id, the same way whichever
way the model was reached: lowercase; the routing prefix a cloud or
gateway adds removed; date and build suffixes removed; dots as hyphens.
Done once, in code, per harness, and tested with real ids.

| Model id | Name |
|---|---|
| `claude-opus-5-5` | `claude-opus-5-5` |
| `claude-sonnet-4-5-20250929` | `claude-sonnet-4-5` |
| `us.anthropic.claude-sonnet-4-5-20250929-v1:0`, on Bedrock | `claude-sonnet-4-5` |
| `claude-sonnet-4-5@20250929`, on Vertex | `claude-sonnet-4-5` |
| `openrouter/anthropic/claude-sonnet-4.5` | `claude-sonnet-4-5` |
| `claude-opus-5-5[1m]` | `claude-opus-5-5` |
| `gpt-5.1-codex` | `gpt-5-1-codex` |
| `gemini-2.5-pro` | `gemini-2-5-pro` |

The vendor stays in the name, so `mini`, `pro` and `flash`, which several
vendors use, never clash, and no one has to pick a family name for each
new model.

**Which number applies: the longest prefix wins**, your `config.toml`
before the model table, then the plain key. For `claude-opus-6-0`:

1. `models.claude-opus-6-0`, `models.claude-opus-6`, `models.claude-opus`,
   `models.claude` in your `config.toml`
2. The same names, in that order, in the model table
3. `context.thresholds.warn_tokens`, for a model nobody knows

A version needs nothing special; it is a longer prefix. The table gets a
version entry only once two versions of a family are measured to differ.
Prefix matching is a fallback, not a guarantee: `gpt-5-mini` borrows
`gpt-5`'s number until the table lists it, as Haiku borrows Opus's today.
Anthropic's older order, `claude-3-5-sonnet`, matches only `claude-3-5`,
`claude-3` and `claude`; an alias in the table can fix that if anyone
still uses those models.

**Shapes weighed:**

| Shape | Why not |
|---|---|
| `context.thresholds.warn_tokens.opus`, with a magic `other` | TOML cannot make `warn_tokens` both a number and a table, so the default needs a reserved name |
| `context.thresholds.opus.warn_tokens` | Shorter, but each per-model setting grows its own family level; a model's overrides are spread across segments |
| `model.context.thresholds…` | Splits the context segment's settings in two; a key starts with the segment it changes |
| Matching blocks, `[[when]] model = "claude-opus-*"` | Patterns, and which block wins when several match; lets any setting vary by model, against R19's few choices |
| Family names Luma HUD picks, `models.opus` | Someone picks a name for every model; `mini`, `pro` and `flash` clash across vendors; dots need quoting |

**Found on the way, 2026-12-17:** v0.2 read the family only from ids
starting `claude-`, so Claude through Bedrock had no family: Sonnet there
turned yellow at Opus's 128K, not 32K, and showed no version. Fixed in
the Claude Code adapter by normalizing the id first, for a v0.2.x patch.

**Open, gathered for the revisit of context colors:** models nobody
knows, known but unmeasured families, a vendor-level entry, `:` in the
rule, display names, how a person finds a model's name, and one
normalizer for every harness. All in
[context's research](segment-groups/context_overview/research.md), *For the revisit:
models, names and the unknown*.

## Decided while building v0.3

Details the questions above did not settle, chosen while building and
agreed with the maintainer on 2026-12-18.

| # | Status | Detail | Answer |
|---|---|---|---|
| B1 | Agreed | Where `set` and `unset` print | Standard error, as S6 says. `install` and `debug` print to standard output, an inconsistency from before v0.3. |
| B2 | Agreed | `set` on a file with a syntax error | Refuses, exit 1, until the file is fixed: the same command would fail again. |
| B3 | Agreed | A table left empty by `unset` | Its header goes too, so no empty `[branch]` is left behind. |
| B4 | Agreed | What `luma-hud settings` lists for models | A person's `models.*` overrides, not the model table's own entries. |
| B5 | Agreed | The debug log's model field | `model_family` becomes `model_key`, the model's name normalized. |
| B6 | Agreed | Width of `luma-hud settings --help` | Some description lines run past 80 columns, up to about 120. |

## Decided since

- **The TOML library: `BurntSushi/toml`.** Agreed with the maintainer on
  2026-12-18. Pure Go, MIT, no dependencies of its own; Luma HUD's second
  dependency, after Cobra. Chosen because `MetaData.Undecoded()` lists
  every key the file has that was not read, which is S7's unknown-key
  report, while the good values are still read; and a syntax error carries
  its line, for `doctor`. Checked against v1.6.0 on 2026-12-18:

  ```
  undecoded: [branch.brnach …]
  parse error line: 2 msg: expected '.' or '=', but got '3' instead
  ```

  | Weighed | Why not |
  |---|---|
  | `pelletier/go-toml/v2` | Close. Faster, which a 20-line file does not need. Its strict mode stops decoding at unknown keys, so keeping the good values means decoding twice. |
  | A parser for a subset of TOML | People write any valid TOML; a partial parser rejects valid files, and the line falls back to defaults without saying why. |
- **Reading time.** One small file per update, well inside R7's 50 ms:
  measured once built, about 3 ms a render with a settings file (median of
  50, 2026-12-18).
- **A segment's choice is `show`, and its third value is `auto`.** Agreed
  with the maintainer on 2026-12-18. TOML cannot make `context.gauge` both
  a value and the table holding `context.gauge.cells`, so the choice takes
  a key of its own: `context.gauge.show = "never" | "always" | "auto"`.
  The ticked conditions are `context.gauge.show_when = [...]`, a list, as
  `color_when` is: first named `conditions`, renamed with the maintainer
  the same day after seeing ten settings written each way, since
  `show_when` reads better beside `color_when`. `show` reads as a sentence and pairs with `color_when`,
  one saying whether a segment appears, the other when it is colored.
  *Auto* was first named *relevant*; renamed because it is familiar from
  `--color=auto` and CSS, short, and honest that Luma HUD decides. Its cost, weighed and accepted: it sits near
  Claude Code's *auto-compact*, mostly in `context.window`.

  | Weighed for the key | Why not |
  |---|---|
  | `display` | *Display choice* already means an appearance preference, such as the separator |
  | `shown` | `color_unless_shown` uses *shown* for "on the line right now" |
  | `mode`, `when`, `trigger` | Say nothing, read oddly, or fit only one of the three values |

  | Weighed for the value | Why not |
  |---|---|
  | `relevant` | The close second: says what it means, but formal, and its key, `relevant_when`, reads worse with it |
  | `when_needed`, `as_needed` | Plain, but two words, and "needed" suggests the person asked |
  | `conditional`, `on_condition` | Exact, but reads like code |
  | `situational`, `contextual` | Taken: a condition tag, and the context facet |
  | `triggered`, `flagged`, `alert` | Read as an alarm; an expensive effort is not wrong |
  | `important`, `useful` | Judgments that make *always* sound less so |
  | `sometimes`, `when`, `when_it_matters`, `on_cue`, `adaptive`, `dynamic`, `smart` | Vague, odd as a setting, or too long |

  | Weighed for the ticked conditions | Why not |
  |---|---|
  | `relevant_when` | Fit *relevant*; reads badly with *auto* |
  | A switch for each condition, `conditions.off_pace = false` | What is ticked spreads over several lines, some only in the defaults |
  | `conditions` | Chosen first. Says it takes condition names, not levels such as `warn`, but says nothing of what they are for. Accepted with `show_when`: it may read as deciding showing on its own, even with `show = "always"`, and as taking levels like `color_when`; `set` rejects a level and names the segment's conditions, and `settings` marks it ignored unless `show` is auto |
- **Conditions have names for the file,** agreed with the maintainer on
  2026-12-18, listed in each design's *Conditions* table, column *Name*:
  lowercase with underscores, unique within a segment. Mostly the design's
  words; shorter where a name can point at the setting holding its number:
  `before_reset` and `after_reset` for `shown_before_reset` and
  `shown_after_reset`; `over_warn` and `over_critical` for `warn_over` and
  `critical_over`; `over_threshold` for Git's `threshold`. Weighed: the
  design's words written out, such as `spending_far_too_much`, which read
  more like English but are longer and point at no number.
- **A facet off is `<facet>.disabled = true`,** agreed with the maintainer
  on 2026-12-18: `git.disabled = true`. v0.3's word for the same switch,
  so `branch.disabled` translates straight to it, and it names the
  exception, as S2 chose. Each segment's `show` is kept while the facet is
  off. Weighed: `git.show = "never"`, which a facet with no always or auto
  would only half fit, and which reads as overriding each segment's `show`;
  `git.off = true`, which reads oddly; `facets.git = false`, apart from the
  facet's other keys, and backwards, with `false` meaning off.
- **The preferred line max is `layout.preferred_line_max`,** 1 by default,
  agreed with the maintainer on 2026-12-18: the glossary's term word for
  word, and "preferred" says it guides. Weighed: `layout.max_lines`, which
  reads as a hard limit, the reading P31 avoided; `layout.lines`, which
  reads as how many lines there are.
- **Showing and color are apart,** stated by the maintainer on
  2026-12-18: "if something shows it, show it; if something colors it,
  color it; if it is colored and not shown, don't show it." `show` and the
  ticked `show_when` decide whether a segment shows; `color_when` decides
  whether a shown segment is colored, by any of its conditions whose tag it
  lists, ticked or not. Color never makes a segment show. So a five-hour
  window set to show only close to a reset, shown there while off pace, is
  amber. Weighed: color only from ticked conditions, which gives two ways to
  stop a color and calls an off-pace window fine. If a combination proves
  confusing in use, `doctor` or `settings` can warn about it (to revisit).
- **v0.3's keys are not carried over,** agreed with the maintainer on
  2026-12-18. Luma HUD is v0.x, which promises no stable settings
  (ADR-0012), and no one depends on v0.3's keys yet, so translating them
  would be code kept for nobody. An old key in `config.toml` is reported
  as unknown, as any unknown key is (S7), and costs nothing else; v0.4's
  release notes announce it, as ADR-0012 asks of a breaking change. Weighed:
  reading old keys as new ones, with `doctor` naming each; rewriting the
  file once on first run; a command to rewrite it.

## Dead ends

None yet.

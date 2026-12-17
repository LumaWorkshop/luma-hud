---
type: mockup
view: slim.example
version: 1
status: draft
date: YYYY-MM-DD
---

<!--
Copy the _template folder to a folder named for the view, such as
slim.core/. A later version is an edit to this file: raise version, set
status back to proposed, and say what changed and why in CHANGELOG.md.
Fill every section; one with nothing real in it
says "None". Delete these comments. The requirements a mockup meets are in
docs/design/views/README.md. Terms are the glossary's. No em-dashes.
Short sentences.
-->

# `slim.example` v1

One sentence: what this view is for, and who looks at it when. Its goals and
non-goals are in [README.md](README.md).

## Standard look

<!-- The typical state, plain, exactly as printed. -->

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%
```

## Variants

<!--
Every variant that looks different: one example per kind, not one per
value. A new variant is needed only when the text, the shape or the style
changes. Each entry: a bold name, the line, then a sentence or two saying
when it happens and what is styled. Together they show every style rule in
the Logic section at least once.
-->

**Session past its best**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37%
```

Context used is past 120K tokens, the warn threshold by default, so the
percent is `warn`. The gauge stays plain.

## Explainer

<!--
Why this view looks like this. What decision each segment informs, after
the information value test in the design principles. What was left out, and
why. Plain words, for someone who has never seen the view.
-->

## Logic

<!--
Stated once, precisely enough to implement and test. Conditions are short
expressions over normalized snapshot fields and setting paths. Where
several style rules match, the later one wins.
-->

**View layout**

```toml
[layout]
groups = [ ["model", "context"], ["five_hour"] ]
```

**Segments**

| Segment | Segment parts | Hides when |
|---|---|---|
| `model` | `name`, `effort` | Never; `model.effort` hides when `model.effort is unknown` |

**Style rules**

| Segment part | Class | Emphasis | When |
|---|---|---|---|
| `context.percent` | `warn` | | `context.tokens >= context.thresholds.warn_tokens` |

**Settings read**

| Setting | Default |
|---|---|
| `context.thresholds.warn_tokens` | 120,000 |

**Width**

<!-- Columns for the standard look and each variant, against R2's 76. -->

| Line | Columns |
|---|---|
| Standard look | 34 |

## Open questions

<!-- What this version does not settle. -->

None.

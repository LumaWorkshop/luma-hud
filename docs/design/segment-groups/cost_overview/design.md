---
type: design
group: group.cost_overview
version: 1
status: provisional
implemented: v0.4
date: 2026-12-18
---

# `group.cost_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
$1.84
```

## Variants

**An API-key account**

```
$1.84
```

The session's cost, as Claude Code reports it, two decimals. Plain. It
sits where usage would be on a subscription (SGR18).

**Spending too much**

```
$3.40
$8.75
```

Past `cost.session.warn_over`, the amount is `warn`, amber; past
`critical_over`, `critical`, red. Set to auto, cost shows only from
the warn amount on. Amounts are per session for the MVP; per day after it
(research, *Ideas for later*).

**A subscription**

```

```

Usage windows are reported, so cost does not apply and hides, holding no
space (SGR19, R6, R46). Usage's segment group shows instead.

**Before the first response**

```

```

Cost is $0.00 until the first response, and nothing yet tells an API-key
account from a subscription, so it hides, holding no space (R46).

**Large amounts**

```
$1234.56
$12,345.67
```

No separator below $10,000, since four digits read easily; one from
$10,000, where five do not. Both `critical`, past $8.

**Longest likely**

```
$1234.56
```

8 columns: a session past $10,000 is not likely.

## Explainer

- **One segment, `cost.session`:** a dollar figure needs no label.
- **Plain until too much:** spend is not a problem in itself; amber and red
  come only past amounts a person can set, per session for the MVP.
- **Never on a subscription** (SGR19): the figure is a list-price estimate,
  not a subscriber's bill.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `cost.session` | Cost | "$1.84": `cost.total_cost_usd`, two decimals; no separator below $10,000, `$1234.56`, and one from it, `$12,345.67` | Always | Any usage window is reported, five-hour or seven-day: a subscription | Hides, also at $0.00: before the first response it may never come (R46) |

**Conditions**

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `cost.session` | Spending too much | `over_warn` | warn | Yes | Cost over `cost.session.warn_over` |
| `cost.session` | Spending far too much | `over_critical` | critical | Yes | Cost over `cost.session.critical_over` |

Always shows cost all the time on an account billed by use; auto shows
it only from the warn amount on. Stated by the maintainer on 2026-12-18.

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `cost.session`, whose `color_when` lists `warn` | `warn` | | Spending too much |
| `cost.session`, whose `color_when` lists `warn` or `critical` | `critical` | | Spending far too much |

**Join rules**

None: one segment.

**Placement**

| | |
|---|---|
| Priority | After `group.context_overview`, in usage's place: an account has usage windows or cost, never both |
| `no_separator_after` | `[]`: the separator before it |
| Backfill | Enabled: it reads alone, so moving up loses nothing |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41).

**Shrinking**

Does not shrink: 8 columns at most, below $10,000.

**Settings read**

| Setting | Default |
|---|---|
| `cost.session.color_when` | `["warn"]` |
| `cost.session.warn_over` | $3, per session: a guess for the MVP, from napkin math in research, *Sessions and their cost*; to revisit |
| `cost.session.critical_over` | $8, per session: the same |

**Width**

| Variant | Columns |
|---|---|
| Standard look, an API-key account | 5 |
| Spending too much | 5, 5 |
| A subscription, before the first response | 0 |
| Large amounts | 8, 10 |
| Longest likely | 8 |

## Open questions

None.

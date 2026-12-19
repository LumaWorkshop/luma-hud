---
type: design
preset: detailed
version: 1
status: provisional
implemented: no
date: 2026-12-19
---

# `detailed` preset

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## At rest

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20% | main
```

`balanced`'s session, with the week calm at 20% used. 57 columns.

## Definition

`balanced`, with the seven-day window always. As segments that are useful
but not needed by most are designed, such as the project facet, each
joins here.

**Facets off:** none.

| Segment | Show | Conditions ticked | Color when | Segment group |
|---|---|---|---|---|
| `usage.seven_day` | Always | `off_pace`, `wont_make_it` | `["warn"]` | [group.usage_overview](../../segment-groups/usage_overview/design.md) |
| Every other segment | As in [balanced](../balanced/design.md) | | | |

**Left as they are:** every other setting, such as the thresholds, the
separator and the preferred line max.

## Open questions

None.

# Design Principles

**Luma HUD — Agent Session Observability and Status Line**

## Vision

Provide immediate, actionable insight into agent sessions, helping users work more efficiently, make better decisions, and become more effective at using AI agents.

Deliver this insight through a compact, readable, and unobtrusive interface that minimizes unnecessary information, surfaces what matters most, and preserves the user's focus.

The goal is not to display as much information as possible, but to deliver the greatest value with the least cognitive overhead.

Claude Code is the beginning, not the boundary. The same insight should be available for any agent harness a person works in: other coding agents, other models, other runtimes, and whatever comes next. Luma HUD's model of a session, and the words it uses for one, belong to Luma HUD, not to any one harness; each harness is a source that fills that model.

**Maximum insight. Minimum distraction. Any agent.**

## Design Goals

| Goal | Description |
| --- | --- |
| **Compact** | Maximize useful information while minimizing screen space. |
| **Minimal** | Display information only when it provides meaningful value. |
| **Readable** | Make information immediately understandable without requiring interpretation or concentration. |
| **Glanceable** | Communicate the important details within a second or two. |
| **Actionable** | Prioritize information that informs decisions or helps users take action. |
| **Context-aware** | Surface information when relevant rather than displaying everything continuously. |
| **Unobtrusive** | Preserve the user's focus and avoid competing with their primary work. |
| **Consistent** | Use predictable placement, terminology, symbols, and colors. |
| **Responsive** | Present current information without introducing noticeable delays. |
| **Trustworthy** | Represent agent state accurately and distinguish facts from estimates. |
| **Adaptable** | Adapt to what matters to each person, the room they will give it, and how much they want to be interrupted, with only a few small appearance preferences. |
| **Educational** | Help users develop a better understanding of agent behavior, limitations, and resource consumption. |

## Guiding Principles

Use these principles to evaluate individual design decisions.

### 1. Signal over noise

The availability of information does not justify displaying it.

### 2. Value over volume

Measure success by improved user effectiveness, not the number of supported metrics.

### 3. Awareness without distraction

Keep users informed without demanding their attention unnecessarily. Use color sparingly (or none at all) and only for maximizing signal and value. As a rule of thumb, not a rule: color the smallest thing that says it. When coloring a small piece tells the same as coloring a larger one, all else equal, color the small one, such as the percent rather than the tokens, or the tokens used rather than the window.

### 4. Progressive disclosure

Make essential information immediately visible and additional details accessible when needed.

### 5. Context determines relevance

An agent waiting for approval is important. The absence of a pending approval generally isn't.

### 6. Recognition over interpretation

Users should recognize meaningful states and conditions without having to mentally process raw data.

### 7. Meaningful change over continuous reporting

Emphasize changes, exceptions, approaching limits, and emerging problems rather than constantly reporting normal conditions.

### 8. Collection does not imply presentation

The system may collect hundreds of data points while displaying only a handful. Collection itself should be purposeful and should not introduce unnecessary resource overhead or expose sensitive information.

### 9. Make the user better, not just better informed

A gauge reports state. This tool should also coach and help users become more efficient. Prefer signals that change the next decision and teach the pattern behind it: when a task should belong to an agent, when a context becomes too polluted to be as effective, when lower effort or a cheaper model would do, how to use less tokens or time to get the same (or a better) result, what are the next best things to work on, where are we right now in the development process.  Over time a user should grow because of the HUD: they should spend fewer tokens, delegate better, waste less of their own time, and should be able to see that trend. The HUD succeeds when the person using it can get better results in less time for less money.

### 10. Control over what matters, not over how it looks

A person decides what matters to them, how much room they will give it, and how much it may distract them, and where the pieces go: like widgets on a dashboard, the segment groups can be moved around, within the lines the person allows. Luma HUD decides how each piece is drawn: the glyphs, the colors, how it shrinks. A few small appearance preferences may be offered where they matter to usability or adoption, such as the separator or the number of cells in the gauge; never just to allow changes. Each has a best-practice default, and nobody needs to touch one. Luma HUD just works for most people, most of the time; control is there for when it matters.

### 11. Help the person get what they asked for

Show what the person asked for. If it doesn't fit, help them make it fit: suggest what could be removed, offer to raise the limit, or help them cancel the request. A limit a person sets tells Luma HUD what they're aiming for; it guides, and is never enforced on them. Luma HUD is here to help.

## Information Value Test

Before adding anything to the default display, ask whether it:

- Improves productivity.
- Enables better decisions.
- Prevents mistakes or wasted work.
- Reveals a problem that needs attention.
- Improves understanding of agent behavior.
- Reduces the need to interrupt or question an agent.
- Makes context switching between tasks easier and more clear.
- Helps users become more effective at working with agents.

If it accomplishes none of these, it probably doesn't belong in the default display.

Even when information provides value, consider whether that value justifies the screen space, visual attention, and cognitive effort it requires. Information that is valuable only occasionally should be displayed conditionally or made available on demand.

## Non-goals

- Displaying every available metric.
- Turning the status line into a monitoring dashboard.
- Maximizing information density at the expense of readability.
- Displaying information solely because it is technically interesting.
- Duplicating information already clearly visible elsewhere.
- Requiring users to constantly monitor their agents.
- Gamifying metrics that do not correlate with meaningful outcomes.
- Offering display preferences for their own sake.

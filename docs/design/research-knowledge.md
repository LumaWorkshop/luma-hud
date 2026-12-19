# Design, knowledge and the program

How what is designed reaches what an agent knows and what the program
does, without copies that drift, without the agent mistaking a maybe for
a fact, and without a thin experience. Raised by the maintainer on
2026-12-19, designing the agent interface, as an idea expected to
resurface across the project.

## The triangle

Three corners pull against each other; most arrangements give up one to
win the other two.

| Corner | Wants |
|---|---|
| **One source of truth** | Each fact written once, nothing to drift |
| **A safe place to think** | A design space full of dead ends and maybes, which the agent never mistakes for fact |
| **A great experience** | The agent knows enough to explain anything, accurately and in plain words |

## The ways weighed

| Way | Where the agent's facts come from | One source | Safe | Experience |
|---|---|---|---|---|
| A. Knowledge written into the skill | Hand-written files, each segment group and setting | No: copies of the design | Yes | Yes |
| B. The agent reads the settled designs | `design.md` of `provisional` and `stable` designs, never research | Yes | No: designs carry open questions and a designer's words; the line between fact and maybe is thin | Mixed |
| C. The program answers; the skill holds only behavior | `luma-hud` describing itself, from the code: `settings --help`, a list of segments with what each shows, `print --why` | Codified: the code is a copy too, but checked, held to the designs by tests | Yes: the agent never reads the design space | Yes: live, exact answers about the person's own session |

## Agreed

**C, with the maintainer on 2026-12-19, as the right way though more
work.** The maintainer's correction, kept: C does not avoid copying; it
codifies the copy, and a codified copy costs more to make than a written
one, A being cheaper. What C buys is a copy that is checked. So the
decision is a pipeline: what is designed flows down into the program, or
a knowledge base, and the project supports that flow as part of how it
works. The design documents stay the workshop, noise and all; the agent
works from the program and its skill.

What the skill holds under C: how to behave, the templates and style
guide, the vocabulary, how to use the commands. What the program holds:
each segment's plain-words description, beside the segment in the code;
the settings and what each is for; what each piece shows now and why.

## Open

- **The pipeline:** how a design change is carried into the program and
  the skill, and checked, as a workflow the project follows. Stated by the
  maintainer on 2026-12-19: a well-documented pipeline, which fires up
  when a design changes, so the codified knowledge is never forgotten;
  agents turn designs into code reliably, with little of the maintainer's
  time once a few have set the pattern. The agent's sketch, approved by
the maintainer the same day as the shape to design, in the agent
interface's work (step 7):
  the trigger, `scripts/check` warning when a design's `version` is past
  its `implemented`, such as "context_overview v3 designed, v2
  implemented"; the recipe, documented for agents to follow: read the
  changelog, update the code and each segment's plain-words description,
  make each changed variant a test, update what the program says about
  itself, check, and mark `implemented`.
- **Generate, assemble, review,** raised by the maintainer on 2026-12-19
  for the vocabulary, perhaps the pipeline's pattern generally: the code
  generates the raw facts, never wrong or forgotten; an agent assembles
  them into something written for people; a person reviews it and has the
  final say. Not written by hand, and not an agent's alone.
- **The vocabulary under C:** generated from the code, replacing the test
  against the glossary agreed earlier the same day
  (agent-interface/research.md, *Words people know*).

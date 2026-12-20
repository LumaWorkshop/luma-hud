# Luma HUD documents

Start here. Each document has one job; read the one that answers your
question, and follow its links.

| Document | Job |
|---|---|
| [setup.md](setup.md) | For users: install Luma HUD and show it in Claude Code's status line. |
| [maintainers.md](maintainers.md) | For maintainers: run your clone's build without reinstalling, check a change, work on the project. |
| [design/design-principles.md](design/design-principles.md) | The vision, the design goals and the nine guiding principles. Why Luma HUD exists and how to judge a design choice. |
| [requirements.md](requirements.md) | What has to be true for Luma HUD to have done its job, numbered R1 onward, with a check for each. |
| [glossary.md](glossary.md) | The words for Luma HUD's concepts, with a status for each. Use a term only once it's here. Agents change it only with approval. |
| [decisions/](decisions/README.md) | One record per settled decision, `ADR-NNNN`, with the reasoning. Records are what bind. |
| [policy/](policy/) | House policies adopted by a decision record and copied here so they travel with the repository: how the command line is designed, what it prints, its exit codes and marks; which Go guides win and what the linters enforce; where configuration, state and cache live. |
| [design/mvp-pivot-proposal.md](design/mvp-pivot-proposal.md) | The pivot, agreed and being applied: slim and full views replaced by control over what matters and the room it takes, changed by talking to the agent. Lists what it would change in the vision, requirements, glossary, records and code. |
| [design/release-plan.md](design/release-plan.md) | The releases from v0.1 to the MVP, and the seams v0.1 must build so later releases add code rather than reshape it. Says when it expires. |
| [design/mvp-roadmap.md](design/mvp-roadmap.md) | The plan: phases to the MVP, each with what to agree first, the pieces, and the proof. The live document. |
| [design/research-cli.md](design/research-cli.md) | The command line: every command, its release, install scopes, help and exit codes, and the alternatives weighed. Research: dead ends are recorded. |
| [design/research-checksums.md](design/research-checksums.md) | Release integrity: the risks, every option from checksums to attestations and immutable releases, what each costs, what Luma HUD does, and a guide for other projects. Research: dead ends are recorded. |
| [design/research-ci.md](design/research-ci.md) | CI and testing on every platform: what runs today, the release check, what GitHub Actions costs, testing by hand so far, and CI on every push. Research: dead ends are recorded. |
| [design/research-gauge.md](design/research-gauge.md) | How to draw a gauge: every glyph candidate, what each fails, and what to test in real terminals. Research: dead ends are recorded. |
| [design/research-homebrew.md](design/research-homebrew.md) | How Luma HUD installs through Homebrew: the tap per organization, cask or formula, macOS and unsigned binaries, what other projects do, and `hud`. Research: dead ends are recorded. |
| [design/research-hud.md](design/research-hud.md) | What goes on the line: every candidate segment scored, the research, and the candidate lines. Research: dead ends are recorded. |
| [design/research-installer.md](design/research-installer.md) | The one-line installer: where it is served from, what it does, what other projects do, and what is open. Research: dead ends are recorded. |
| [design/research-knowledge.md](design/research-knowledge.md) | How what is designed reaches what an agent knows and what the program does: the triangle of one source, a safe place to think, and a great experience; the program answers, through a pipeline from design. Research: dead ends are recorded. |
| [design/research-lines.md](design/research-lines.md) | One line or several: what is decided, the evidence, and the open questions about a composite of several lines. Research: dead ends are recorded. |
| [design/research-settings.md](design/research-settings.md) | Settings for v0.3: which keys, how `set`, `unset` and `settings` behave, which layers are read, and what a bad file does. Research: dead ends are recorded. |
| [design/research-segment.md](design/research-segment.md) | How a segment is shaped: what it returns, style classes and color schemes, segment groups and fitting the terminal. What is agreed and what is open. Research: dead ends are recorded. |
| [design/segment-groups/](design/segment-groups/) | A folder per segment group: `purpose.md`, why it exists; `design.md`, how it looks and works, in every variant; its changelog; its research. From a template. The code implements the accepted design (ADR-0020, which says what goes where). |
| [design/agent-interface/](design/agent-interface/) | How a person changes Luma HUD by talking to their agent: the `hud` skill and the commands it runs. `purpose.md`, `design.md`, `research.md`, the steps in `work.md`, and the build in `plan.md`. |
| [design/presets/](design/presets/) | A folder per preset: its definition and one mockup, from a template (ADR-0020). |
| [design/views/](design/views/) | Views and presets, for v0.6: a view is a person's settings saved under a name, and a preset a view built into Luma HUD. `research.md`, and the steps in `work.md`. The old slim and full views are in `views/archived/`, kept as history. |
| [design/views/archived/](design/views/archived/README.md) | The old slim and full views, archived on 2026-12-19. A folder per view: its versioned mockups, with style, explainer and logic; its changelog; its own research. From a template. The code implements the accepted mockup (ADR-0011). |
| [design/pipeline.md](design/pipeline.md) | From design to program: how a design change reaches the code and what the program says about itself, the check that warns when a design is ahead, and the recipe agents follow. |
| [design/prior-art.md](design/prior-art.md) | What exists already, what Luma HUD takes from each tool and what it rejects. |
| [design/agent-session-data-catalog.md](design/agent-session-data-catalog.md) | Everything Luma HUD could show, with its source and its value, by the vision's *Information Value Test*. Candidates, not a plan. |
| [design/programming-language-selection.md](design/programming-language-selection.md) | Why Go, with the alternatives weighed. |

How the documents relate: the **principles** say why; the **requirements** say
what; the **glossary** says what words mean; **decisions** say how, one choice
at a time; the **roadmap** says when. The other design documents hold evidence.

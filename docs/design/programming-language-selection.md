# Programming Language Selection

**Project:** Luma — Agent Session Observability / Status Line  
**Decision:** Go  
**Status:** Proposed architecture decision, pending performance validation  
**Date:** 2026-12-16

## Decision

Implement the Luma status-line tool in Go and distribute it as a native executable for each supported operating system and CPU architecture.

Go offers the best overall balance of startup performance, resource efficiency, portability, development complexity, and maintainability for this use case. The objective is not to select the fastest programming language in isolation, but to select a language that supports a responsive, lightweight tool that can be installed easily and operated reliably across many simultaneous agent sessions.

Use a short-lived executable for rendering. Do not require a background service in the initial implementation.

## Context

Luma intends to expose information about agent sessions, including model and reasoning effort, context utilization, subscription usage, Git state, work items, agent activity, and verification results. The companion display-data catalog describes the broader set of information that could eventually be collected and displayed.

Claude Code is the initial integration. The design should permit additional agent runtimes and presentation interfaces without coupling the core implementation to Claude Code.

### How Claude Code executes a status line

Claude Code provides two distinct mechanisms:

| Mechanism | Purpose |
| --- | --- |
| `/statusline` | Configures a status line, potentially by generating a script. |
| `statusLine.command` | Executes the configured command to render the status line throughout the session. |

The configured command is **not** a one-time script generator. Claude Code starts it at session startup or resumption and invokes it again as the interface receives updates. It sends the harness snapshot, a JSON object, through standard input and renders the command's standard output.

Update triggers include assistant messages, completion of context compaction, permission mode changes, usage-window resets, and other interface events. An optional refresh interval is available for time-dependent or externally sourced information. The documented event debounce is 300 ms, and Claude Code may cancel a status-line command that is still running when another update supersedes it.

A Go executable can be configured directly as the command; an intermediary Bash or Python script is not required.

Example configuration:

```json
{
  "statusLine": {
    "type": "command",
    "command": "luma-statusline"
  }
}
```

The executable must be available on the shell's PATH, or the command should specify its correctly quoted absolute path.

An optional setting of `"refreshInterval": 1` requests additional refreshes every second. The initial implementation should use event-driven refreshes by default and enable periodic refresh only when the selected display features warrant it.

Source: [Claude Code status-line execution and updates][statusline-updates]; [manual configuration][statusline-config].

## Selection criteria

| Criterion | Importance | Rationale |
| --- | --- | --- |
| Process startup and render latency | Critical | A fresh command process runs for each update; startup overhead is recurrent. |
| Low CPU and memory overhead | Critical | Many sessions may refresh concurrently, including during background work. |
| Simple installation | High | Users should not need to install a separate language runtime or dependency manager. |
| Cross-platform distribution | High | Luma supports macOS, Linux, and Windows environments. |
| Maintainability | High | The tool will evolve to support additional information sources, integrations, and rendering capabilities. |
| Concurrency and cancellation | High | Integrations may need bounded parallel requests and reliable cleanup. |
| JSON and terminal I/O | High | Native status-line input is structured JSON; output is terminal text. |
| Testability | High | Rendering, normalization, caching, and lifecycle handling must be predictable. |
| Binary size | Medium | Particularly relevant when distributing many independent Luma tools. |
| Maximum compute throughput | Low | This workload primarily reads, transforms, and formats small amounts of data. |

## Alternatives considered

The comparisons below are engineering judgments about typical implementations, not results from a benchmark.

| Language | Startup profile | Distribution | Principal trade-off |
| --- | --- | --- | --- |
| **Go** | Low expected overhead | Native per-platform executable | Balance of performance and implementation simplicity; runtime and binary size still matter. |
| Rust | Low expected overhead | Native per-platform executable | Excellent resource control, potentially smaller overhead, but greater implementation complexity for this project's anticipated workload. |
| C/C++ | Low expected overhead | Native per-platform executable | Greater control and potentially smaller footprint; more engineering effort for safe, portable integrations. |
| Python | Interpreter startup and imports | Interpreter plus dependencies, or packaged executable | Excellent prototyping and integration ergonomics, less attractive for frequent short-lived invocation and distribution. |
| TypeScript / Node.js | Runtime startup and module initialization | Runtime plus dependencies, or bundled/packaged executable | Productive ecosystem; additional runtime overhead and packaging considerations. |
| TypeScript / Bun | Runtime startup; potentially competitive | Runtime or compiled executable | Viable alternative if benchmarks and platform support satisfy requirements. |
| Bash / PowerShell | Interpreter startup plus any invoked processes | Script and required utilities | Fine for a small prototype; portability, parsing, complex state handling, and subprocess churn become burdensome at scale. |

Rust is the strongest alternative if measurements demonstrate that Go's startup time, memory consumption, or binary size is unacceptable. No such bottleneck has been established.

## Why Go

### 1. Repeated execution favors a low-overhead native command

The application should parse input, load only necessary state, render the result, and terminate promptly. A compiled Go executable normally avoids launching a separate interpreter and loading application modules at each refresh.

Go includes a runtime, garbage collector, and initialization costs; it is not inherently zero-overhead. The expectation of fast startup must be measured using the real application rather than an empty executable.

### 2. Straightforward distribution

Go can build native executable artifacts for multiple OS and CPU targets using its standard toolchain. A pure-Go implementation can typically be distributed without requiring Go to be installed on the destination machine.

The proposed initial targets are:

- macOS: arm64 and amd64.
- Linux: arm64 and amd64.
- Windows: amd64 and arm64, subject to testing.

Prefer pure-Go dependencies and avoid CGO unless a concrete integration justifies it. Native dependencies and platform-specific functionality can complicate cross-compilation, static linking, and packaging. One executable is produced per target, not one universal executable for every operating system.

See [Go build command][go-build] and [Go platform/build documentation][go-platforms].

### 3. Productivity and maintainability

Go provides appropriate standard-library functionality for JSON decoding, filesystem operations, subprocess execution, HTTP clients, timing, testing, and bounded concurrent work. Its type system can define a normalized session data model and distinguish missing values from real zero values.

Use Go's concurrency facilities where independent collection work benefits from them. Do not introduce goroutines, network operations, or parallel collection into the render path merely because they are available.

### 4. Extensibility

The same language can support an installer, Claude Code adapter, lifecycle hook handler, data collectors, state store, status-line renderer, and eventual optional observability service. This allows shared types and behavior without requiring the host to install multiple runtimes.

This does not require every Luma tool to use Go. The decision applies to this tool and any components that naturally share its implementation.

## Performance expectations

### Scale of repeated execution

For a nominal one-second periodic refresh per running session:

| Concurrent sessions | Nominal invocations per hour |
| ---: | ---: |
| 1 | 3,600 |
| 5 | 18,000 |
| 10 | 36,000 |
| 20 | 72,000 |
| 50 | 180,000 |

These are illustrative timer-driven counts, calculated as sessions × 3,600. Actual invocation counts vary with event-driven updates, debounce behavior, cancellations, and runtime scheduling.

If each invocation consumes 5 ms of CPU time, 20 sessions refreshing once per second would consume roughly 0.1 CPU-seconds per second, equivalent to 10% of one logical CPU core on average, excluding host orchestration and additional event-driven work. This is an illustration, not a measured CPU cost.

### Proposed performance targets

Measure full process invocation on representative machines, including startup, stdin decode, local state access, formatting, and stdout write.

| Metric | Proposed goal |
| --- | --- |
| Common warm-filesystem render median | At most 10 ms |
| Common render p95 | At most 20 ms |
| Common render p99 | At most 50 ms |
| Slow-path render | Return cached/partial output within a target budget of 100 ms where controllable |
| Network calls during rendering | Zero |
| Background process | None required for basic functionality |
| Performance under parallel sessions | No noticeable UI delay, uncontrolled process growth, or sustained resource consumption disproportionate to the selected features |

These are design targets, not Claude Code limits or promises. Process launch, OS scheduling, disk behavior, and external cancellation can prevent an absolute wall-clock guarantee. Track memory use as peak resident memory per invocation and aggregate memory under concurrency; establish numerical memory and package-size budgets after baseline measurement.

## Architectural implications

The language will not rescue an implementation that performs costly data collection on every refresh. Keep the rendering path separate from the collection path.

```mermaid
flowchart TD
    A[Claude Code native JSON] --> R[Short-lived Go renderer]
    H[Agent lifecycle hooks] --> S[Session state and cache]
    C[Git, task tracker, CI, OS collectors] --> S
    S --> R
    R --> O[Terminal status line]
    S -. Optional future integration .-> D[Dashboard or fleet monitoring]
```

### Rendering path

- Read the harness snapshot, JSON, from stdin.
- Determine which configurable segments are actually enabled.
- Read lightweight, session-scoped cached observations where needed.
- Calculate inexpensive derived values such as countdowns.
- Format output for the available terminal width.
- Write only display output to stdout, then exit.
- On missing or stale data, use a clearly defined fallback instead of blocking.

### Collection path

- Capture lifecycle events with hooks rather than attempting to infer all agent state inside the renderer.
- Cache Git observations using a bounded freshness policy. A small local Git query may be acceptable in an early implementation if benchmarks justify it.
- Do not synchronously call remote task trackers, GitHub/GitLab, CI, or telemetry providers during display rendering.
- Perform expensive collection separately, with explicit timeouts and per-source freshness rules.
- Prefer a shared cache for costly account-wide or repo-wide observations instead of repeating identical work independently in every session.

### State and reliability

- Use session identity and relevant repository/host identity to scope data.
- Start with small JSON files or an equivalently simple local store, written atomically. Multiple writers must be serialized or merged safely; atomic replacement alone does not prevent lost updates.
- Consider SQLite if concurrent writers, queries, or retention requirements make file-based state unsuitable.
- Treat absent, stale, and zero-valued observations distinctly.
- Keep the renderer safe under cancellation and partial state updates.
- Keep authentication secrets and sensitive prompt/tool contents out of display output and default caches.

### Evolution

1. **Standalone executable:** native JSON rendering and inexpensive local observations.
2. **Hook-backed session state:** event-driven activity tracking and cached integrations; still no mandatory service.
3. **Optional collector/service:** shared collection across sessions and machines, richer integration data, and reuse by dashboards or centralized Luma observability.

Do not adopt a daemon solely to optimize process startup. Introduce one when profiling or cross-session coordination provides a demonstrated reason.

## Validation plan

Before finalizing the language decision, benchmark a representative Go implementation:

1. Build release binaries for the supported target platforms.
2. Use realistic recorded, sanitized native JSON input, a representative display configuration, and cached hook/collector state.
3. Measure repeated full process launches, not only in-process render function timing.
4. Test warm and cold filesystem scenarios, minimal and rich layouts, large repositories, cache misses, and unavailable integrations.
5. Measure median, p95, p99 and maximum observed wall time; CPU time, peak resident memory, binary size, and subprocess count.
6. Run 1, 5, 10, and 20 concurrent simulated sessions with event-driven and periodic refresh patterns. Verify that cache writes remain correct and the system recovers from interrupted commands.
7. Measure actual behavior inside Claude Code as well as synthetic process benchmarks. Confirm output freshness, lack of visible stalls, and acceptable overhead.
8. If targets are missed, profile first: distinguish process startup, JSON and rendering, Git/subprocess cost, filesystem contention, and host scheduling. Optimize the actual bottleneck before considering another language.

No comparative benchmarks have been run as part of this decision document. A small equivalent Rust prototype is justified only if Go fails important measured requirements, or if other constraints make the comparison valuable.

## Consequences and reconsideration criteria

**Benefits:** portable native distribution, a lightweight render path, reusable integration code, and relatively low implementation complexity.

**Costs:** platform-specific releases and testing, nonzero Go runtime/initialization cost, dependency and binary-size management, and explicit design for cross-process state and cancellation.

Revisit this decision if:

- Measured startup overhead in Go dominates rendering cost and cannot meet the latency or resource budget.
- Binary size or target-platform requirements cannot be satisfied without undesirable dependencies.
- A supported integration requires a different execution model.
- Luma adopts a shared implementation/runtime policy that materially changes deployment or maintenance costs.

## References

- [Claude Code status-line configuration and behavior][statusline]
- [Claude Code status-line update triggers][statusline-updates]
- [Claude Code manual status-line configuration][statusline-config]
- [Claude Code hooks reference][hooks]
- [Go build command reference][go-build]
- [Go platform/build documentation][go-platforms]
- [Go standard library][go-stdlib]

Related Luma document: *Everything we could display* (Agent Session Data Catalog). The catalog specifies candidate display data; this decision explains the programming-language choice and its performance and architectural implications.

[statusline]: https://code.claude.com/docs/en/statusline
[statusline-updates]: https://code.claude.com/docs/en/statusline#when-the-status-line-updates
[statusline-config]: https://code.claude.com/docs/en/statusline#manually-configure-a-status-line
[hooks]: https://code.claude.com/docs/en/hooks
[go-build]: https://pkg.go.dev/cmd/go
[go-platforms]: https://go.dev/doc/install/source
[go-stdlib]: https://pkg.go.dev/std

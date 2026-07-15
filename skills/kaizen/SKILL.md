---
name: kaizen
description: Capture explicit requests to improve an agentic harness, list pending improvements, or search previously captured improvements. Use only when the user explicitly asks to preserve an improvement, confirms capture, or asks to inspect Kaizen's queue or history.
compatibility: Requires the kaizen executable on PATH and permission to run it.
---

# Kaizen

Kaizen records deliberate improvements to agent permissions, instructions, skills, configuration, and orchestration. It is not automatic memory and must not capture ordinary events or inferred frustration.

## Capture

Run `kaizen capture` only when the user explicitly asks to save an improvement or confirms that it should be captured.

Provide both the observed behavior and desired behavior:

```bash
kaizen capture --observation "<what happened>" --desired "<what should happen instead>" --context "<relevant context>" --project "<project path>" --agent "<agent, if known>" --session "<session, if known>" --tags "<comma-separated tags>" --json
```

Omit optional flags when their values are unknown. If `--project` is omitted, Kaizen records the command's current working directory. Do not invent agent, session, tags, or context.

After success, tell the user the captured improvement ID. Never capture automatically.

## Read

When the user asks what remains pending, run:

```bash
kaizen list --status pendiente --json
```

Use `--status all` only when the user asks for the complete history. Optional filters include `--project` and `--limit`.

## Search

When the user asks whether a topic or similar request was captured, run:

```bash
kaizen search --json "<keywords>"
```

Search covers every status by default. Add `--status` or `--project` only when requested or clearly relevant.

## Boundaries

- Capture only explicit improvement intent.
- Capture the problem and desired outcome, not a speculative implementation.
- Do not modify, triage, approve, reject, or apply entries in Stage 1.
- Do not read the SQLite file directly; use the CLI's JSON output.

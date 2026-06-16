---
title: How it works
parent: Explanations
nav_order: 1
---

# How it works

SKILL Evals runner is an MCP server built on the
[Model Context Protocol Go SDK](https://github.com/modelcontextprotocol/go-sdk).
This page explains the architecture, the evaluation loop,
and the key design choices that shaped the implementation.

## Architecture

Agent skills store their expected behaviour in an `evals/evals.json` file.
When you call `run_skill_evals`,
the server reads those definitions and drives evaluation
by issuing one `sampling/createMessage` request to the connected MCP client per entry.
The client's LLM executes the prompt and returns a response,
which the server collects alongside the expected output and assertions
so you can grade the results.

```text
┌──────────────────────────────────────────────┐
│  MCP host  (e.g. Claude Desktop, Visual Studio Code)    │
│                                              │
│  ┌─────────────────┐    sampling/            │
│  │  skill-tests-   │◄───createMessage────►  LLM
│  │  runner (stdio) │                         │
│  └────────┬────────┘                         │
│           │ reads                            │
└───────────┼──────────────────────────────────┘
            │
    skill directory/
    ├── SKILL.md          ← forwarded as system prompt (optional)
    └── evals/
        └── evals.json    ← one entry per eval
```

The server communicates over stdio using the MCP stdio transport.
The MCP host (Visual Studio Code, Claude Desktop) manages the process lifecycle
and proxies sampling requests to its own LLM backend.

## Evaluation flow

For each entry in `evals.json` the server:

1. Builds a user message from the eval `prompt`
   and appends any listed `files` as relative path references.
2. Sends a `sampling/createMessage` request to the MCP client,
   using `SKILL.md` as the system prompt when it exists.
3. Records the model response, model name, stop reason,
   and any sampling error.
4. Continues to the next eval regardless of individual failures.

Results are returned as a single JSON object
with per-eval outcomes and aggregate pass/fail counts.

## Design decisions

### Sampling over direct LLM calls

The server never calls an LLM directly.
It delegates to the MCP client via `sampling/createMessage`
so the same model, credentials, and context window
the user already has configured are used automatically.
This means the eval runs under exactly the same conditions
as real skill invocations —
no separate API keys, no model mismatches.

### Non-blocking failures

A single eval that fails — for example, because the prompt triggers a content policy block —
does not abort the run.
The `error` field on that result captures the failure reason,
and the remaining evals execute normally.
This design makes the full result set available even when a subset of evals are broken,
which is more useful for iterative eval authoring than a fail-fast approach.

### SKILL.md as system prompt

When a skill ships its own instructions in `SKILL.md`,
forwarding them as the system prompt ensures the LLM is evaluated
in the same context a real user would invoke it.
Without this, the LLM evaluates the prompt in a blank context,
which can produce results that diverge from real-world skill behaviour.

## Related

- [`run_skill_evals` reference](../references/tool.md) — input, output, error behaviour
- [`evals.json` format](../references/evals-format.md) — file schema
- [Your first skill evaluation](../tutorials/) — hands-on walkthrough

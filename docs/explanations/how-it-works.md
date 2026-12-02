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

## Plugin lifecycle

The evaluation loop supports four lifecycle hooks
that let you run custom Go code at well-defined points in the suite.

```text
BeforeAll
│
├─ for each eval:
│   BeforeEach → CreateMessage → AfterEach
│
AfterAll
```

Each hook group is a separate Go interface.
You provide compiled `.so` plugin files;
the runner loads them with `plugin.Open` and calls the exported `Plugin` symbol.

**Why four separate interfaces instead of one?**

A single monolithic interface would require every plugin to implement all four methods,
even when only one is needed.
With separate interfaces,
a plugin that only wants to log suite results implements only `AfterAllPlugin`.
The Go type system enforces the contract at load time rather than at call time,
so a wrong implementation is caught before any eval runs.

**Why `.so` plugins instead of a scripting hook or subprocess?**

Plugins share the same process as the runner,
which means they have direct access to the `mcp.CreateMessageParams` struct
and can mutate it in place before the sampling call.
An out-of-process hook would require serialisation of those types,
which adds latency and loses the ability to intercept the request at the struct level.

### How errors propagate

The four lifecycle groups have different failure semantics by design:

- `BeforeAll` errors abort the suite —
  if suite-level setup fails, running evals would produce meaningless results.
- `BeforeEach` and `AfterEach` errors are scoped to the current eval —
  one broken plugin does not stop the rest of the suite from running.
- `AfterAll` errors are returned to the caller alongside the assembled output —
  the caller receives the results even if the post-processing step fails.

## Related

- [`run_skill_evals` reference](../references/tool.md) — input, output, error behaviour
- [Plugin interface reference](../references/plugins.md) — interface signatures and build requirements
- [`evals.json` format](../references/evals-format.md) — file schema
- [Use plugins to extend eval runs](../how-to-guides/use-plugins.md) — step-by-step guide
- [Your first skill evaluation](../tutorials/) — hands-on walkthrough

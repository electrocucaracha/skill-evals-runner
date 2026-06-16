---
title: Home
nav_order: 1
---

# SKILL Evals runner

SKILL Evals runner is an [MCP](https://modelcontextprotocol.io) server
that validates agent skills by executing their evaluation suites.

Connect it to any MCP host that supports sampling —
Claude Desktop, Visual Studio Code with Copilot, or the MCP Inspector —
and call the `run_skill_evals` tool with a path to a skill directory.
The server reads each entry in `evals/evals.json`,
issues a `sampling/createMessage` request to the connected LLM,
and returns a structured result with the full response,
expected output, and assertions for each eval.

## Why use it

Agent skills define their expected behaviour in `evals/evals.json`.
Without a runner, validating those evals means manually prompting the LLM
and checking output by hand.
SKILL Evals runner automates the sampling loop
so you can validate all evals in a single tool call
and review the results in a consistent JSON format.

## Documentation sections

| Section                         | Contents                                            |
| ------------------------------- | --------------------------------------------------- |
| [Tutorials](tutorials/)         | Guided first experience — start here if you are new |
| [How-to guides](how-to-guides/) | Goal-oriented recipes for common tasks              |
| [Reference](references/)        | Complete tool and file-format reference             |
| [Explanations](explanations/)   | Architecture, evaluation flow, and design decisions |

---
title: Tutorials
nav_order: 2
has_children: false
---

# Your first skill evaluation

In this tutorial you will build `skill-tests-runner`,
connect it to Visual Studio Code with Copilot,
create a minimal skill with one eval entry,
and call `run_skill_evals` to see a structured result.

By the end you will understand:

- how the server reads `evals/evals.json` and drives sampling
- what a successful eval result looks like
- how `SKILL.md` is used as a system prompt

This tutorial takes about 15 minutes.

## Before you begin

You need:

- Go 1.25 or later — verify with `go version`
- [Visual Studio Code](https://code.visualstudio.com) with the
  [GitHub Copilot](https://marketplace.visualstudio.com/items?itemName=GitHub.copilot)
  extension enabled and signed in
- Git

## Step 1 — Clone and build the server

Clone the repository:

```bash
git clone https://github.com/electrocucaracha/skill-tests-runner
cd skill-tests-runner
```

Build the binary:

```bash
make build
```

You should see a `skill-tests-runner` binary in the current directory.
Verify it starts correctly:

```bash
./skill-tests-runner --help
```

The output lists the `serve` subcommand,
which starts the MCP server on stdio and waits for an MCP host to connect.

## Step 2 — Connect the server to Visual Studio Code

In your Visual Studio Code workspace,
create `.vscode/mcp.json` (or open it if it already exists)
and add the following entry:

```json
{
  "servers": {
    "skill-tests-runner": {
      "command": "/path/to/skill-tests-runner/skill-tests-runner",
      "args": ["serve", "--config", "/path/to/config.toml"]
    }
  }
}
```

Replace `/path/to/skill-tests-runner` with the absolute path to the directory you cloned.

Save the file.
Visual Studio Code detects the change and registers the server with Copilot Chat.
You can confirm it is active by opening Copilot Chat
and checking that `run_skill_evals` appears in the available tools.

## Step 3 — Create a sample skill

Create a directory to represent a minimal skill:

```bash
mkdir -p /tmp/my-first-skill/evals
```

Create an optional instructions file:

```bash
cat > /tmp/my-first-skill/SKILL.md << 'EOF'
# My First Skill

This skill answers questions about Go programming.
EOF
```

Create one eval entry:

```bash
cat > /tmp/my-first-skill/evals/evals.json << 'EOF'
{
  "skill_name": "my-first-skill",
  "evals": [
    {
      "id": 1,
      "prompt": "What is a goroutine?",
      "expected_output": "A goroutine is a lightweight thread managed by the Go runtime.",
      "assertions": [
        "mentions the Go runtime",
        "explains concurrency"
      ]
    }
  ]
}
EOF
```

The `expected_output` and `assertions` fields are not sent to the LLM.
They exist so you can grade the response after the run.

## Step 4 — Run your first evaluation

Open Copilot Chat in Visual Studio Code (`Ctrl+Shift+I` / `Cmd+Shift+I`).

Ask Copilot to run the evaluation:

```text
Use run_skill_evals to evaluate the skill at /tmp/my-first-skill
```

Copilot calls `run_skill_evals` through the MCP server.
The server reads your `evals/evals.json`,
forwards `SKILL.md` as the system prompt,
sends the prompt to the LLM via `sampling/createMessage`,
and returns a structured result.

You should see output similar to:

```json
{
  "skill_name": "my-first-skill",
  "total": 1,
  "succeeded": 1,
  "failed": 0,
  "results": [
    {
      "id": 1,
      "prompt": "What is a goroutine?",
      "expected_output": "A goroutine is a lightweight thread managed by the Go runtime.",
      "assertions": ["mentions the Go runtime", "explains concurrency"],
      "response": "A goroutine is a lightweight thread managed by the Go runtime...",
      "model": "copilot/auto",
      "stop_reason": "end_turn"
    }
  ]
}
```

`succeeded: 1` means the sampling request completed without an error.
Compare `response` against `expected_output` and `assertions` to grade the result.

## What you accomplished

You ran an end-to-end evaluation:
the server read your eval file,
used `SKILL.md` as context for the LLM,
and returned a structured result you can inspect or automate.

## Where to go next

- [Connect to other MCP hosts](../how-to-guides/quickstart.md) —
  Claude Desktop and the MCP Inspector
- [Write more eval entries](../how-to-guides/write-evals.md) —
  multi-entry files, file attachments, and assertion patterns
- [`run_skill_evals` reference](../references/tool.md) —
  complete input and output schema
- [How it works](../explanations/how-it-works.md) —
  architecture and design decisions behind the server

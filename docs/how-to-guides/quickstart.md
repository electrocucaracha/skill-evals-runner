---
title: Quickstart
parent: How-to guides
nav_order: 1
---

# Connect SKILL Evals runner to an MCP host

Connect the `skill-tests-runner` binary to your MCP host
so you can call `run_skill_evals` from Copilot Chat,
Claude Desktop, or the MCP Inspector.

## Prerequisites

- `skill-tests-runner` binary built and available on your filesystem —
  see [Your first skill evaluation](../tutorials/) if you have not built it yet
- One of:
  - Visual Studio Code with the GitHub Copilot extension (recommended)
  - [Claude Desktop](https://claude.ai/download)
  - Node.js 18+ (for MCP Inspector)

## Build the binary

If you have not built it yet:

```bash
git clone https://github.com/electrocucaracha/skill-tests-runner
cd skill-tests-runner
make build
```

The binary is written to `./skill-tests-runner`.

## Connect to Visual Studio Code

Add the server to `.vscode/mcp.json` in your workspace:

```json
{
  "servers": {
    "skill-tests-runner": {
      "command": "/absolute/path/to/skill-tests-runner",
      "args": ["serve", "--config", "/absolute/path/to/config.toml"]
    }
  }
}
```

Save the file.
Visual Studio Code registers the server and exposes `run_skill_evals` in Copilot Chat.

{: .note }
Pass `--config /path/to/config.toml` in `args` to load plugin hooks at startup.
See [Use plugins](use-plugins.md) for the TOML configuration file format.

{: .note }
You can also run directly from source without building first:

```json
{
  "servers": {
    "skill-tests-runner": {
      "command": "go",
      "args": [
        "run",
        "/path/to/skill-tests-runner/cmd/skill-tests-runner/",
        "serve"
      ]
    }
  }
}
```

Source runs are slower to start; prefer the binary for day-to-day use.

## Connect to Claude Desktop

Open the Claude Desktop configuration file:

- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

Add the server under `mcpServers`:

```json
{
  "mcpServers": {
    "skill-tests-runner": {
      "command": "/absolute/path/to/skill-tests-runner",
      "args": ["serve", "--config", "/absolute/path/to/config.toml"]
    }
  }
}
```

Restart Claude Desktop after saving.
The `run_skill_evals` tool appears in the tool picker on the next launch.

## Connect to MCP Inspector

MCP Inspector is useful for ad-hoc testing without configuring a full MCP host:

```bash
npx @modelcontextprotocol/inspector ./skill-tests-runner serve
```

A browser UI opens at `http://localhost:5173`.
Select the `run_skill_evals` tool, fill in `skill_path`, and submit.

## Next steps

- [Write eval entries](write-evals.md) — author an `evals/evals.json` for your skill
- [`run_skill_evals` reference](../references/tool.md) — complete input and output schema
- [Use plugins](use-plugins.md) — load plugin hooks at startup with `--config`

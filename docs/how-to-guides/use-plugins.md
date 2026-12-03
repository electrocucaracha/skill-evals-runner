---
title: Use plugins to extend eval runs
parent: How-to guides
nav_order: 3
---

# Use plugins to extend eval runs

Run custom Go code before or after evaluations
by registering plugin shared libraries via a TOML configuration file loaded at server startup.

## Prerequisites

- `skill-tests-runner` connected to an MCP host —
  see [Quickstart](quickstart.md)
- Go 1.25 or later with CGO enabled (`CGO_ENABLED=1`)
- The `github.com/electrocucaracha/skill-tests-runner` module available locally
  (required when your plugin imports `evals.Eval`, `runner.EvalResult`, or `runner.Output`)

{: .note }
Go plugins require a C toolchain and are not supported on Windows.

## Choose the lifecycle group

Select the interface that matches when your code should run:

| You want to run code…                                | Interface to implement |
| ---------------------------------------------------- | ---------------------- |
| Once before any eval starts                          | `BeforeAllPlugin`      |
| Before every eval's sampling request (can mutate it) | `BeforeEachPlugin`     |
| After every eval's sampling request                  | `AfterEachPlugin`      |
| Once after all evals complete                        | `AfterAllPlugin`       |

## Write the plugin

Create a directory for your plugin and add a `main.go` file.
The package name must be `main`.
Export a variable named `Plugin` with the concrete type that implements your chosen interface.

### BeforeAll example — print suite start

```go
package main

import (
    "context"
    "fmt"
)

type startLogger struct{}

func (startLogger) BeforeAll(_ context.Context, skillName string) error {
    fmt.Printf("=== starting evals for skill: %s ===\n", skillName)
    return nil
}

// Plugin is the symbol loaded by run_skill_evals.
var Plugin startLogger
```

### BeforeEach example — cap token budget

```go
package main

import (
    "context"

    "github.com/electrocucaracha/skill-tests-runner/internal/evals"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type tokenCapper struct{}

func (tokenCapper) BeforeEach(_ context.Context, _ evals.Eval, params *mcp.CreateMessageParams) error {
    if params.MaxTokens > 1024 {
        params.MaxTokens = 1024
    }
    return nil
}

var Plugin tokenCapper
```

### AfterEach example — fail on empty response

```go
package main

import (
    "context"
    "errors"

    "github.com/electrocucaracha/skill-tests-runner/internal/evals"
    "github.com/electrocucaracha/skill-tests-runner/internal/runner"
)

type responseChecker struct{}

func (responseChecker) AfterEach(_ context.Context, _ evals.Eval, result *runner.EvalResult) error {
    if result.Error == "" && result.Response == "" {
        return errors.New("model returned an empty response")
    }
    return nil
}

var Plugin responseChecker
```

### AfterAll example — write a summary file

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/electrocucaracha/skill-tests-runner/internal/runner"
)

type summaryWriter struct{}

func (summaryWriter) AfterAll(_ context.Context, out *runner.Output) error {
    line := fmt.Sprintf("%s: %d/%d passed\n", out.SkillName, out.Succeeded, out.Total)
    return os.WriteFile("eval-summary.txt", []byte(line), 0o644)
}

var Plugin summaryWriter
```

## Build the plugin

Compile each plugin as a shared library:

```bash
go build -buildmode=plugin -o myplugin.so ./path/to/plugin/
```

The output `.so` must be built with the **same Go toolchain version** as the running
`skill-tests-runner` binary.
Use `go version` to confirm they match.

## Register the plugin

Plugins are declared in a **TOML server configuration file** that you create once.
The server loads it at startup, so you never need to pass plugin paths on individual
`run_skill_evals` calls.

### 1. Create the configuration file

Create a TOML file anywhere on disk, for example `~/.config/skill-tests-runner/config.toml`:

```toml
[plugins]
before_all  = ["/path/to/startlogger.so"]
before_each = ["/path/to/tokencapper.so"]
after_each  = ["/path/to/responsechecker.so"]
after_all   = ["/path/to/summarywriter.so"]
```

Use absolute paths to avoid ambiguity.
Relative paths are resolved from the working directory of the `skill-tests-runner` process.

### 2. Pass the file to the server via `--config`

Supply the path with the `--config` flag when registering the server in your MCP host.

**Visual Studio Code** (`.vscode/mcp.json`):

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

**Claude Desktop** (`claude_desktop_config.json`):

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

The server loads the plugins once on startup.
Every subsequent `run_skill_evals` call uses them automatically — no extra arguments needed.

You can register multiple plugins in a single group.
They run in the order listed:

```toml
[plugins]
after_each = ["/path/to/assert_format.so", "/path/to/record_latency.so"]
```

## Verify the plugin loaded

If a plugin fails to load, `run_skill_evals` returns an error before running any evals.
Common causes:

| Error message                                        | Cause                                                             |
| ---------------------------------------------------- | ----------------------------------------------------------------- |
| `opening plugin … no such file or directory`         | The path does not point to a valid `.so` file.                    |
| `missing exported 'Plugin' symbol`                   | The `.so` does not export a variable named `Plugin`.              |
| `'Plugin' symbol does not implement BeforeAllPlugin` | The exported `Plugin` type has the wrong method signature.        |
| `plugin was built with a different version`          | Toolchain mismatch — rebuild the plugin with the same Go version. |

## Related

- [Plugin interface reference](../references/plugins.md) — full interface signatures and build requirements
- [`run_skill_evals` reference](../references/tool.md) — required call input and plugin behavior
- [Plugin lifecycle design](../explanations/how-it-works.md#plugin-lifecycle) — design rationale

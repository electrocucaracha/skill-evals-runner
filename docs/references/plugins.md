---
title: Plugin interface reference
parent: Reference
nav_order: 3
---

# Plugin interface reference

The `run_skill_evals` tool supports Go plugin shared libraries (`.so` files)
that hook into four phases of the evaluation lifecycle.
This page describes the interface each lifecycle group requires,
the exported symbol contract,
and the build requirements.

## Symbol contract

Every plugin `.so` file must export a package-level variable named `Plugin`
whose concrete type satisfies the interface for its lifecycle group.
The runner loads the symbol with `plugin.Lookup("Plugin")`
and type-asserts it to the expected interface.
A missing symbol or a wrong concrete type causes a load-time error
that aborts the entire suite.

Because all four interfaces are distinct Go types,
a single `.so` cannot satisfy more than one lifecycle group.
Register separate `.so` files for each group you want to use.

## Interfaces

### BeforeAllPlugin

```go
type BeforeAllPlugin interface {
    BeforeAll(ctx context.Context, skillName string) error
}
```

Called once before the first eval runs.
Receives the skill name from `evals.json`.
Returning a non-nil error aborts the entire suite;
no evals run.

### BeforeEachPlugin

```go
type BeforeEachPlugin interface {
    BeforeEach(ctx context.Context, eval evals.Eval, params *mcp.CreateMessageParams) error
}
```

Called before every eval's `sampling/createMessage` request.
Receives the full `evals.Eval` entry and a pointer to the sampling parameters.
The plugin may mutate `params` —
for example, to adjust `MaxTokens`, override `ModelPreferences`,
or prepend content to `SystemPrompt`.
Returning a non-nil error aborts that eval and records the error in `results[].error`;
`AfterEachPlugin` hooks do not run for that eval.

### AfterEachPlugin

```go
type AfterEachPlugin interface {
    AfterEach(ctx context.Context, eval evals.Eval, result *EvalResult) error
}
```

Called after every eval's sampling request,
regardless of whether the model call succeeded.
`result.Error` is already populated when the call failed.
The plugin may read or annotate `result`.
Returning a non-nil error overwrites `result.Error`.

### AfterAllPlugin

```go
type AfterAllPlugin interface {
    AfterAll(ctx context.Context, out *Output) error
}
```

Called once after the last eval completes,
with a pointer to the aggregated `Output`.
The plugin may annotate `out` before it is returned to the caller.
Returning a non-nil error is propagated to the caller;
the `Output` that was assembled is still returned alongside the error.

## EvalResult fields available to plugins

`AfterEachPlugin` receives an `*EvalResult`.
`AfterAllPlugin` receives an `*Output` containing a `[]EvalResult`.

| Field             | Type       | Description                                              |
| ----------------- | ---------- | -------------------------------------------------------- |
| `id`              | `int`      | Eval identifier from `evals.json`.                       |
| `prompt`          | `string`   | The prompt sent to the LLM.                              |
| `expected_output` | `string`   | Expected output from `evals.json` (empty when not set).  |
| `assertions`      | `[]string` | Assertions from `evals.json` (nil when not set).         |
| `response`        | `string`   | Raw text returned by the LLM. Empty when `error` is set. |
| `model`           | `string`   | Model identifier reported by the sampling client.        |
| `stop_reason`     | `string`   | Stop reason reported by the sampling client.             |
| `error`           | `string`   | Sampling or plugin error. Empty on success.              |

## Build requirements

Plugins must be compiled with `go build -buildmode=plugin`
using the **same** Go toolchain version,
the **same** module path for any shared types,
and CGO enabled.

```bash
go build -buildmode=plugin -o myplugin.so ./myplugin/
```

{: .warning }
Go plugins are **not** supported on Windows.
They require CGO and a compatible C toolchain on Linux and macOS.

Plugins that import `github.com/electrocucaracha/skill-tests-runner` types
(`evals.Eval`, `runner.EvalResult`, `runner.Output`)
must use the same module version as the running binary.
A version mismatch causes a runtime panic when the type assertion executes.

## Related

- [`run_skill_evals` reference](tool.md) — tool input and plugin error behavior
- [Use plugins to extend eval runs](../how-to-guides/use-plugins.md) — startup config file and registration steps
- [Plugin lifecycle design](../explanations/how-it-works.md#plugin-lifecycle) — design rationale

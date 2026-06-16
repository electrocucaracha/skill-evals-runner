---
title: run_skill_evals
parent: Reference
nav_order: 1
---

# `run_skill_evals`

Validates an agent skill by running each entry in its `evals/evals.json` file.

## Input

| Parameter    | Type     | Required | Description                                                                     |
| ------------ | -------- | -------- | ------------------------------------------------------------------------------- |
| `skill_path` | `string` | yes      | Absolute or relative path to the skill directory containing `evals/evals.json`. |
| `plugins`    | `object` | no       | Lifecycle plugin hooks. See [plugins](#plugins) below.                          |

### plugins

Groups plugin `.so` paths into four lifecycle lists.
Omit any list to skip that lifecycle group.

| Field         | Type       | Required | Description                                                        |
| ------------- | ---------- | -------- | ------------------------------------------------------------------ |
| `before_all`  | `[]string` | no       | Paths to `.so` files invoked once before the first eval runs.      |
| `before_each` | `[]string` | no       | Paths to `.so` files invoked before every eval's sampling request. |
| `after_each`  | `[]string` | no       | Paths to `.so` files invoked after every eval's sampling request.  |
| `after_all`   | `[]string` | no       | Paths to `.so` files invoked once after the last eval completes.   |

Each path must point to a compiled Go plugin shared library (`.so`).
The library must export a package-level variable named `Plugin`
that implements the interface corresponding to its lifecycle group —
see [Plugin interface reference](plugins.md).

Plugins within a list run in the order they appear.

**Example with all four groups:**

```json
{
  "skill_path": "/path/to/my-skill",
  "plugins": {
    "before_all": ["/path/to/setup.so"],
    "before_each": ["/path/to/inject_headers.so"],
    "after_each": ["/path/to/assert_format.so"],
    "after_all": ["/path/to/report.so"]
  }
}
```

## Output

```json
{
  "skill_name": "my-skill",
  "total": 3,
  "succeeded": 2,
  "failed": 1,
  "results": [
    {
      "id": 1,
      "prompt": "What does this function do?",
      "expected_output": "Explanation of the function.",
      "assertions": ["mentions return value", "mentions error handling"],
      "response": "This function reads a file and returns its contents...",
      "model": "copilot/auto",
      "stop_reason": "end_turn"
    },
    {
      "id": 2,
      "prompt": "Refactor this code",
      "error": "sampling/createMessage: Request Failed: 400 ..."
    }
  ]
}
```

### Output fields

| Field                       | Type       | Description                                                   |
| --------------------------- | ---------- | ------------------------------------------------------------- |
| `skill_name`                | `string`   | Value of `skill_name` from `evals.json`.                      |
| `total`                     | `int`      | Total number of evals executed.                               |
| `succeeded`                 | `int`      | Evals that completed without a sampling error.                |
| `failed`                    | `int`      | Evals that produced a sampling error.                         |
| `results`                   | `[]object` | Per-eval outcomes; one entry per eval in `evals.json`.        |
| `results[].id`              | `int`      | Eval identifier from `evals.json`.                            |
| `results[].prompt`          | `string`   | The prompt sent to the LLM.                                   |
| `results[].expected_output` | `string`   | Expected output from `evals.json`. Present only when defined. |
| `results[].assertions`      | `[]string` | Assertions from `evals.json`. Present only when defined.      |
| `results[].response`        | `string`   | Raw text returned by the LLM. Empty when `error` is set.      |
| `results[].model`           | `string`   | Model identifier reported by the sampling client.             |
| `results[].stop_reason`     | `string`   | Stop reason reported by the sampling client.                  |
| `results[].error`           | `string`   | Sampling error message. Present only when the request failed. |

## Error behaviour

A sampling failure on one eval does not abort the run.
The `error` field on that result captures the failure reason,
and the remaining evals execute normally.
`failed` is incremented for every result that carries a non-empty `error`.

Plugin errors follow different rules depending on the lifecycle group:

| Lifecycle group | Error effect                                                                                       |
| --------------- | -------------------------------------------------------------------------------------------------- |
| `before_all`    | Aborts the entire suite; no evals run and the tool returns an error.                               |
| `before_each`   | Aborts the current eval and records the error in `results[].error`; remaining evals continue.      |
| `after_each`    | Records the error in `results[].error`; remaining evals continue.                                  |
| `after_all`     | The tool returns an error after the Output is assembled; results are still returned to the caller. |

Plugin load errors (missing `.so` file, missing `Plugin` symbol, wrong interface)
abort the entire suite before any eval runs.

## Related

- [`evals.json` format](evals-format.md) — file schema and field reference
- [Write eval entries](../how-to-guides/write-evals.md) — how to author the file
- [How it works](../explanations/how-it-works.md) — evaluation flow and design decisions

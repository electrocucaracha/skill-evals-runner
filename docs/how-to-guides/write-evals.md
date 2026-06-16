---
title: Write eval entries
parent: How-to guides
nav_order: 2
---

# Write eval entries for a skill

Add an `evals/evals.json` file to a skill directory
so `run_skill_evals` can validate it.

## Prerequisites

- A skill directory with at least a `SKILL.md` or some source files to reference
- `skill-tests-runner` connected to an MCP host —
  see [Quickstart](quickstart.md)

## Create the directory structure

Inside your skill directory, create the `evals` subdirectory:

```bash
mkdir -p path/to/my-skill/evals
```

The file must be at `evals/evals.json` relative to the skill root.
`run_skill_evals` resolves it by joining `skill_path` with `evals/evals.json`.

## Write the file

Create `evals/evals.json` with the following structure:

```json
{
  "skill_name": "my-skill",
  "evals": [
    {
      "id": 1,
      "prompt": "Describe what this skill does in one sentence.",
      "expected_output": "A concise one-sentence description of the skill.",
      "assertions": [
        "mentions the primary capability",
        "does not include implementation details"
      ]
    }
  ]
}
```

- `skill_name` is a human-readable label used in result output.
  It does not have to match the directory name.
- `evals` must contain at least one entry.
- `id` values must be unique integers within the file.

## Reference files in a prompt

Use the `files` field to append file paths to the user message.
Paths are relative to the skill root:

```json
{
  "id": 2,
  "prompt": "Review this implementation for correctness.",
  "expected_output": "Identifies the off-by-one error on line 12.",
  "files": ["src/parser.go", "src/parser_test.go"],
  "assertions": [
    "mentions line 12",
    "suggests a fix",
    "does not rewrite unrelated code"
  ]
}
```

The server appends each path to the prompt text before sending
the `sampling/createMessage` request.
The LLM sees the paths but does not read file contents —
`files` is informational context, not file ingestion.

## Write effective assertions

Assertions are strings you check manually after the run.
They are never sent to the LLM.
Write them as verifiable claims, not vague intent:

| Less useful       | More useful                           |
| ----------------- | ------------------------------------- |
| `"is accurate"`   | `"mentions the return type is error"` |
| `"explains well"` | `"uses the word goroutine"`           |
| `"good format"`   | `"response is fewer than 100 words"`  |

## Avoid content policy blocks

Prompts that resemble security attack vectors
may be blocked by the sampling client's content policy,
causing the eval to fail with a `400` error rather than a model response.

- Avoid enumerated usernames like `user1, user2, user3`.
  Use domain-specific names instead (`alice`, `order-service`).
- Avoid prompt patterns that resemble injection attempts.

## Validate the file

Run `run_skill_evals` once with your skill path
to confirm the file parses and at least one sampling request succeeds:

```text
Use run_skill_evals with skill_path set to /path/to/my-skill
```

Check `succeeded` in the result.
A `failed` count greater than zero means at least one sampling request errored —
inspect the `error` field on those results.

## Next steps

- [`evals.json` format reference](../references/evals-format.md) —
  complete field reference and schema
- [`run_skill_evals` reference](../references/tool.md) —
  output fields and error behaviour

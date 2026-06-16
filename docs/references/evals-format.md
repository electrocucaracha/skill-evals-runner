---
title: evals.json format
parent: Reference
nav_order: 2
---

# `evals.json` format

Each skill that supports automated evaluation ships an `evals/evals.json` file
inside its skill directory.

## File location

`run_skill_evals` resolves the file by joining `skill_path` with `evals/evals.json`:

```text
skill-directory/
├── SKILL.md          # optional — forwarded as system prompt during sampling
└── evals/
    └── evals.json    # required by run_skill_evals
```

## Schema

```json
{
  "skill_name": "my-skill",
  "evals": [
    {
      "id": 1,
      "prompt": "What does this function do?",
      "expected_output": "Explanation of the function.",
      "files": ["src/main.go"],
      "assertions": ["mentions return value", "mentions error handling"]
    }
  ]
}
```

### Top-level fields

| Field        | Type       | Required | Description                                                         |
| ------------ | ---------- | -------- | ------------------------------------------------------------------- |
| `skill_name` | `string`   | yes      | Human-readable name of the skill under test. Used in result output. |
| `evals`      | `[]object` | yes      | List of eval entries. Must contain at least one entry.              |

### Eval entry fields

| Field             | Type       | Required | Description                                                                           |
| ----------------- | ---------- | -------- | ------------------------------------------------------------------------------------- |
| `id`              | `int`      | yes      | Unique numeric identifier. Used to correlate entries with results.                    |
| `prompt`          | `string`   | yes      | User message sent to the LLM via `sampling/createMessage`.                            |
| `expected_output` | `string`   | no       | Description of the expected response. Not sent to the LLM; used for grading.          |
| `files`           | `[]string` | no       | Paths relative to the skill root. Appended to the user message as context.            |
| `assertions`      | `[]string` | no       | Verifiable claims the response should satisfy. Not sent to the LLM; used for grading. |

## Example — multiple evals with file references

```json
{
  "skill_name": "code-reviewer",
  "evals": [
    {
      "id": 1,
      "prompt": "Review the following function for correctness.",
      "expected_output": "Identifies the off-by-one error on line 12.",
      "files": ["examples/buggy.go"],
      "assertions": [
        "mentions off-by-one error",
        "suggests a fix",
        "does not rewrite unrelated code"
      ]
    },
    {
      "id": 2,
      "prompt": "Is this code idiomatic Go?",
      "expected_output": "Notes that error returns should be checked.",
      "files": ["examples/unchecked.go"],
      "assertions": [
        "references Go error handling conventions",
        "does not suggest changes unrelated to idioms"
      ]
    }
  ]
}
```

## Content policy considerations

Avoid prompt patterns that resemble security attack vectors —
for example, enumerated usernames such as `user1, user2, user3`.
Use realistic or domain-specific identifiers (`alice`, `order-service`) instead.
Such patterns may be blocked by the sampling client's content policy,
causing the eval to fail with a `400` error rather than a model response.

## Related

- [`run_skill_evals` tool](tool.md) — how the file is consumed and what is returned
- [Write eval entries](../how-to-guides/write-evals.md) — step-by-step guide

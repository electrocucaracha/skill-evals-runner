# SKILL Evals runner

An MCP server that validates agent skills by running their evaluation suites.

## What problem does it solve?

Agent skills define their expected behaviour through `evals/evals.json` files,
but there is no standard way to execute those evals against a live LLM.
SKILL Evals runner bridges that gap:
it reads the eval definitions and issues one `sampling/createMessage` request
to the connected MCP client per entry,
returning the model responses alongside the expected outputs and assertions
so you can grade the results.

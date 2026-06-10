# SKILL Evals runner

<!-- markdown-link-check-disable-next-line -->

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![GitHub Super-Linter](https://github.com/electrocucaracha/skill-evals-runner/workflows/Lint%20Code%20Base/badge.svg)](https://github.com/marketplace/actions/super-linter)

<!-- markdown-link-check-disable-next-line -->

![visitors](https://visitor-badge.laobi.icu/badge?page_id=electrocucaracha.skill-evals-runner)
[![Scc Code Badge](https://sloc.xyz/github/electrocucaracha/skill-evals-runner?category=code)](https://github.com/boyter/scc/)
[![Scc COCOMO Badge](https://sloc.xyz/github/electrocucaracha/skill-evals-runner?category=cocomo)](https://github.com/boyter/scc/)


An MCP server that validates agent skills by running their evaluation suites.

## What problem does it solve?

Agent skills define their expected behaviour through `evals/evals.json` files,
but there is no standard way to execute those evals against a live LLM.
SKILL Evals runner bridges that gap:
it reads the eval definitions and issues one `sampling/createMessage` request
to the connected MCP client per entry,
returning the model responses alongside the expected outputs and assertions
so you can grade the results.

---
name: gitea-agent-retro
description: Convert repeated Codex failures in this Gitea repository into the smallest durable guidance change. Use after the same correction recurs, a repository-specific rule caused rework, or harness instructions have drifted from repository facts.
---

# Gitea Agent Retrospective

## Read First

- Read the applicable `AGENTS.md` and skill.
- Identify concrete repeated failures, corrections, or stale references.
- Confirm the proposed rule against repository code, tests, `Makefile`, and
  contributor documentation.

## Promotion Rules

Add guidance only when the issue is repeated, durable, repository-specific,
and likely to prevent real rework.

- Root `AGENTS.md`: short constraints that apply to nearly every task.
- Nested `AGENTS.md`: subtree-only constraints.
- Skill: repeatable workflow, selection logic, checks, and output expectations.
- ADR: one durable product or technical decision and its alternatives.
- `.codex/rules`: approval behavior for commands outside the sandbox.
- `.codex/config.toml`: runtime defaults only.

Do not copy rules already enforced by a reliable existing linter unless the
agent must know the rule before choosing an approach. Do not add one-off task
details, temporary environment state, or generic engineering advice.

## Verification

Check that the new guidance has one owner, does not conflict with nearer
instructions, uses container commands, and links to repository facts rather
than duplicating large documents.

## Completion Output

State the repeated failure, smallest guidance change, target file, evidence,
and why that layer owns the rule.

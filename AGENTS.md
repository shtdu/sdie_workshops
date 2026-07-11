# Agent Operating Contract

This file is the entry point for AI-assisted work in this repository. Read it
with `CONTEXT.md`, the active OpenSpec change, and the upstream contribution
guide before editing code.

## Authority Order

1. The current user request and safety constraints.
2. The active change under `openspec/changes/`.
3. Domain language and boundaries in `CONTEXT.md`.
4. This file and tool-specific guidance such as `CLAUDE.md`.
5. Existing Gitea conventions in nearby code and `CONTRIBUTING.md`.

If two sources conflict, stop expanding scope and follow the higher source.
Record any material resolution in the active OpenSpec design.

## Mandatory Start

- Inspect `git status` and preserve unrelated user changes.
- Run `openspec list --json`; for active work, also run
  `openspec status --change <id> --json`.
- Read every context file returned by
  `openspec instructions apply --change <id> --json` before implementation.
- Trace an existing local pattern before introducing a new abstraction.

## Domain And Architecture

- Use the ubiquitous language from `CONTEXT.md` in artifacts, code comments,
  test names, and review notes.
- Keep HTTP parsing and template data in `routers/web`, query semantics in the
  owning model options, and presentation in `templates`.
- Treat repository tag rows as a read model shared by Repository References
  and Release Management. Do not bypass that projection with a second source
  of truth for the Tags page.
- Prefer the smallest change that completes the specified vertical behavior;
  do not add a service layer unless it owns real domain behavior.

## OpenSpec Workflow

- User-visible behavior changes require an OpenSpec change before code edits.
- Proposals define intent and MECE scope. Specs define normative behavior.
  Designs record boundaries and tradeoffs. Tasks name executable evidence.
- Keep artifacts coherent as discoveries occur. Do not silently let code
  diverge from the active spec.
- AI agents draft and update every artifact. Human participants review,
  approve, reject, or request revisions; they are never assigned manual
  documentation work.

## Constraint Harness

The harness is described in `docs/ai/ENGINEERING_HARNESS.md`. Its core rule is
that instructions become enforceable checks:

- Intent: `openspec validate --all --strict`
- Go behavior: focused unit tests and SQLite integration tests
- UI contract: integration assertions plus `make lint-templates`
- Code style: `make fmt` followed by a clean diff review
- Traceability: requirement scenarios map to named automated tests

Never claim a gate passed unless its command was run successfully in the
current worktree. Record skipped gates and the reason.

## Issue #31998 Workshop Guardrails

- Do not search for, fetch, or read the pull request that implements Gitea
  Issue #31998, including patches, review comments, or copied diffs.
- Derive the solution only from the issue statement, this repository, and the
  existing Branches and Commits search paths.
- Keep search limited to tag names. Do not add API search, fuzzy search,
  release-body search, or client-side filtering unless a new spec requires it.
- Follow Gitea translation policy: add the English source key only; Crowdin
  owns translations for other locales.

## Definition Of Done

Work is complete only when all OpenSpec tasks are checked, relevant scenarios
pass, formatting and template checks pass, the active delta is synchronized
to the main spec, and the change is archived. A human review decision remains
outside agent completion and must not be fabricated.

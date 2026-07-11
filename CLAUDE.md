# Claude Code Guidance

Read `AGENTS.md` first. It is the repository-wide contract. Read `CONTEXT.md`
for domain language and the active OpenSpec artifacts for the current intent.

Use the generated `/opsx:*` commands under `.claude/commands/opsx/` for the
OpenSpec lifecycle. Before implementation, resolve the active change and read
the context paths returned by OpenSpec instead of assuming filenames.

For Issue #31998, do not browse or retrieve its implementation pull request.
Explore only the local Branches, Commits, and Tags paths. Generate all specs,
designs, tasks, test evidence, and documentation for human review; never ask a
human role to write an artifact manually.

Use the verification commands in `docs/ai/ENGINEERING_HARNESS.md`, and report
facts from command output rather than inferred success.

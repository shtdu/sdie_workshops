# AI Engineering Harness

## Decision Model

The project uses constraints as executable boundaries, not as prose advice.
DDD supplies ownership and vocabulary; MECE partitions scope and evidence so
gaps and duplicate responsibilities are visible.

| Constraint layer | Source of truth | Evidence |
| --- | --- | --- |
| Intent | Active OpenSpec proposal and specs | Strict OpenSpec validation |
| Architecture | `CONTEXT.md` and active design | File-level dependency trace |
| Implementation | Existing Gitea patterns and tasks | Focused diff and tests |
| User behavior | Given/When/Then scenarios | SQLite integration tests |
| Presentation | Templates and English locale | HTML assertions and template lint |
| Delivery | Completed task checklist | Commands run in the current worktree |

These layers are mutually exclusive by responsibility and collectively cover
the change from intent through verified delivery.

## Agent And Human Roles

Agents explore, propose, specify, design, implement, test, and update evidence.
Humans review those generated artifacts and make approval decisions. A human
must not be assigned a manual documentation task to move the workflow forward.

Agents may specialize, but ownership remains explicit:

- Explorer: read-only architecture and pattern discovery.
- Spec agent: OpenSpec proposal, requirements, scenarios, and design.
- Implementation agent: code and template changes constrained by the spec.
- Verification agent: automated checks and evidence review.
- Human reviewer: approve, reject, or request a generated revision.

## Required Gates For Tag Search

The canonical entry point is:

```bash
./tools/harness/verify-tags-search.sh
```

It executes these gates from the repository root:

```bash
openspec validate --all --strict
go test -tags 'sqlite sqlite_unlock_notify' ./models/repo -run TestFindReleasesOptions
make test-sqlite#TestViewTagsList
make lint-templates
make fmt
git diff --check
```

`openspec` 1.6.0 requires Node.js 20.19 or newer. The SQLite integration gate
is the executable BDD boundary: its subtests use Given/When/Then names and map
directly to OpenSpec scenarios. The integration target also requires Git LFS.
The verifier discovers compatible Node and Poetry executables in common
per-user installation paths when the current shell selects an older Node or
does not expose Poetry on `PATH`.
For this workshop baseline, create Poetry's `.venv` with Python 3.12 before
`poetry install --no-root`; the locked `regex` version has no Python 3.13 wheel.

## Evidence Rules

- A checkbox is completed only after its stated evidence exists.
- A command result is evidence only for behavior that command actually covers.
- A failed or skipped gate stays visible; it is never translated into success.
- Tests must observe rendered behavior, not only internal query construction.
- The verifier checks the final diff against every normative scenario before
  the OpenSpec change is archived.

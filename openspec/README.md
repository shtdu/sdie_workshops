# OpenSpec Workspace

This repository uses the project-local `sdie-driven` OpenSpec schema to connect
specification, design, implementation planning, and verification evidence.

## Standard Extension Layout

- `config.yaml`: selects `sdie-driven` and supplies repository context and rules.
- `schemas/sdie-driven/schema.yaml`: defines artifacts, dependencies, and apply behavior.
- `schemas/sdie-driven/templates/`: templates injected by OpenSpec for each artifact.
- `changes/<change-id>/`: change-local planning and verification artifacts.
- `specs/<capability>/spec.md`: archived source-of-truth capability specifications.

The built-in `spec-driven` schema only tracks proposal, specs, design, and tasks.
The project-local schema extends that workflow with domain modeling, BDD, HLD,
an application/page-layer contract, an executing plan, and verification.

## Compatibility Boundary

`sdie-driven` is forked from the OpenSpec 1.6.0 `spec-driven` schema. Keep the
official artifact fields, instructions, baseline dependencies, and all official
template sections intact:

| Official artifact | Official dependency |
| --- | --- |
| `proposal` | none |
| `specs` | `proposal` |
| `design` | `proposal` |
| `tasks` | `specs`, `design` |

SDIE adds `domain-model`, `bdd`, `hld`, `apl-contract`, `executing-plan`, and
`verification`. The extended apply gate requires both the official `tasks`
artifact and the SDIE `verification` artifact; task tracking remains the
official `tasks.md` contract.

SDIE may add sections such as `Non-Goals` or `Test Strategy` to an official
template. It may also append dependencies or completion instructions needed to
connect SDIE artifacts, but must not remove, rename, or weaken the official
sections, instructions, or baseline dependencies.

When upgrading OpenSpec, compare the four official artifact definitions and
template sections against the newly installed `spec-driven` schema before
changing any SDIE extension.

## Change Flow

```bash
openspec new change <change-id>
openspec status --change <change-id>
openspec instructions <artifact-id> --change <change-id>
openspec instructions apply --change <change-id>
openspec validate <change-id>
```

Follow the dependency order reported by `openspec status`; do not create change
artifacts from an untracked template directory or removed hook scripts.

## Schema Maintenance

```bash
openspec schema validate sdie-driven
openspec schema which sdie-driven
```

Keep schema changes backward-compatible with active changes, or update each
change's `.openspec.yaml` and missing artifacts in the same change.

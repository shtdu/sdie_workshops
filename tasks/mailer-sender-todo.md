# Todo: Isolate the Legacy Mail Sender

## Implementation Tasks

- [x] Capture the reverse-engineered behavior and package design.
- [x] Add sender characterization tests and record RED.
- [x] Move message and transport implementations into the sender package.
- [x] Update production and test call sites.
- [x] Run focused UT and incoming-email IT.
- [x] Run architecture, lint, build, and diff quality gates.

## Evaluation Results

- Baseline UT:
  `go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/... -count=1`
  passed before implementation.
- RED:
  `go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/sender -count=1`
  failed before implementation because `NewMessageFrom`, `Send`, and
  `LoginAuth` did not exist.
- GREEN sender UT: the same command passed after the move.
- Mailer UT:
  `go test -tags 'sqlite sqlite_unlock_notify' ./services/mailer/... -count=1`
  passed.
- Private router compile test:
  `go test -tags 'sqlite sqlite_unlock_notify' ./routers/private -count=1`
  passed.
- Incoming-email IT: `make test-sqlite#TestIncomingEmail` passed after the
  required Git LFS CLI was installed.
- Backend lint: `make lint-backend` passed.
- Build: `TAGS='sqlite sqlite_unlock_notify' make build` passed.
- Architecture checks:
  - gomail Go references exist only in `services/mailer/sender`.
  - concrete gomail message conversion is private to sender; callers use the
    library-independent `Message.GetHeader` and `Message.WriteTo` methods.
  - `services/mailer/mailer.go` is 80 lines.
  - `go.mod` and `go.sum` are unchanged.
- Final diff and status checks are recorded in the handoff summary.

## Out Of Scope

- E2E and UI smoke: no browser-visible behavior or rendered surface changes.
- Dependency replacement: gomail remains pinned at the current version.

## Harness Improvements

- Replaced workstation paths, fixed runtime versions, historical task names,
  fixed database tags, and fixed backend examples in the persistent testing
  guidance with environment discovery and task-local command templates.
- Kept resolved test names, backend choices, build options, and temporary
  environment overrides in task todo evidence instead of `AGENTS.md` or the
  reusable Skill reference.

# Plan: Isolate the Legacy Mail Sender

## SDIE Phase

Design.

## Architecture

- `services/mailer/sender/message.go` owns `Message`, construction, headers,
  MIME generation, and the only concrete gomail message conversion.
- `services/mailer/sender/sender.go` owns the sender contract and synchronous
  multi-message delivery adapter.
- Transport details are split into `smtp.go`, `smtp_auth.go`, `sendmail.go`,
  and `dummy.go` without changing their implementations.
- `services/mailer/mailer.go` selects a sender and owns the worker queue; all
  mail composition remains in the parent mailer service but depends only on
  `sender.Message`.

## MECE Task Split

1. Add sender contract and characterization tests and record the expected RED
   compile failure before the package exists.
2. Move message and transport code without logical edits.
3. Update production message producers and queue types to the sender package.
4. Update unit and incoming-email integration tests to avoid gomail outside the
   sender boundary.
5. Verify package tests, incoming SMTP integration, architecture constraints,
   lint, build, and diff integrity.

## Public Contracts

- Move `Message`, `NewMessage`, `NewMessageFrom`, `LoginAuth`, and `NtlmAuth`
  from `mailer` to `mailer/sender`.
- Expose library-independent `Message.GetHeader` and `Message.WriteTo` methods;
  keep conversion to the concrete gomail message type private to sender.
- Add `sender.Sender`, implemented by `SMTPSender`, `SendmailSender`, and
  `DummySender`.
- Add `sender.Send(Sender, ...*Message) error` with the same nil-configuration
  and gomail delivery behavior.
- Keep `mailer.SendAsync`, changing only its parameter type to
  `...*sender.Message`.
- Do not retain aliases in the parent package because they would obscure the
  intended ownership boundary.

## Six Cross-Checks

- Business Analysis x Technical Design: the package boundary directly reduces
  the future dependency-replacement blast radius.
- Business Analysis x Engineering Implementation: all gomail usage moves behind
  one package while existing mail producers remain intact.
- Business Analysis x Quality Verification: full-repository import search and
  behavior tests make the isolation and equivalence requirements observable.
- Technical Design x Engineering Implementation: package ownership follows the
  upstream Gitea PR #32618 shape without importing later behavior changes.
- Technical Design x Quality Verification: sender tests protect message and
  transport contracts; integration testing protects real SMTP flow.
- Engineering Implementation x Quality Verification: focused tests, backend
  lint, build, and diff inspection guard the atomic move.

## Risks And Controls

- Risk: moving exported message types misses a producer.
  Control: compile all affected packages and search every constructor/type use.
- Risk: a cleanup changes mail behavior.
  Control: preserve statements verbatim and reject unrelated diff hunks.
- Risk: tests continue importing gomail and leave a hidden replacement site.
  Control: enforce the repository-wide source search acceptance check.
- Risk: large-file movement hides semantic changes.
  Control: compare moved blocks against the original and run characterization
  tests before broader checks.

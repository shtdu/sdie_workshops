# Spec: Isolate the Legacy Mail Sender

## SDIE Phase

Specification.

## Business Context

- Gitea's outgoing mail path depends on the unmaintained
  `gopkg.in/gomail.v2` package.
- Replacing the dependency while message construction, SMTP, sendmail,
  authentication, and queue management share one file creates an unnecessarily
  large blast radius.
- This change establishes a package boundary so a later dependency replacement
  can be implemented entirely inside `services/mailer/sender`.

## Structured Requirements

### Added

- Add a `services/mailer/sender` package that owns message serialization and
  the SMTP, sendmail, and dummy sender implementations.
- Add an explicit synchronous sender entry point used by queue delivery, test
  mail delivery, and the incoming-email integration test.

### Modified

- Keep `services/mailer/mailer.go` focused on sender selection, template
  initialization, queue management, and asynchronous enqueueing.
- Update all message producers to construct `sender.Message` values.

### Removed

- Remove direct gomail imports and references from every Go package outside
  `services/mailer/sender`.
- Remove message construction and transport implementations from
  `services/mailer/mailer.go`.

## Behavior Contract

- Message headers, subject prefix, date, generated or explicit Message-ID,
  plain-text and HTML MIME bodies remain unchanged.
- SMTP protocol selection, TLS setup, HELO, authentication priority, envelope
  sender, recipients, DATA writes, errors, and QUIT behavior remain unchanged.
- Sendmail command arguments, CRLF conversion, timeout, pipe closing, and error
  precedence remain unchanged.
- Dummy delivery and queue logging remain unchanged.
- A missing mail configuration keeps the existing synchronous and asynchronous
  no-op/error-log behavior.

## Acceptance Criteria / BDD

- Given the current message inputs and mail settings, when a message is
  serialized after the refactor, then its observable MIME output and headers
  match the pre-refactor behavior.
- Given any configured mail protocol, when `NewContext` initializes delivery,
  then it selects the same SMTP, sendmail, or dummy implementation.
- Given a message is queued or sent synchronously, when delivery occurs, then
  the same envelope sender, recipient, body, logging, and error behavior apply.
- Given the repository Go sources are searched for gomail, then every match is
  under `services/mailer/sender`.
- Given the refactor is complete, then `mailer.go` contains only queue
  orchestration and is no more than 80 lines.

## Boundaries

- No dependency version, configuration, API, database, template, or UI change.
- No SMTP hardening, address sanitization, error cleanup, or unrelated mailer
  refactor is included.
- The later gomail replacement is a separate atomic change.

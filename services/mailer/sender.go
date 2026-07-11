// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package mailer

import "io"

// MessageSender sends an email message via the underlying transport (SMTP,
// sendmail, etc.). Implementations are responsible for the actual delivery.
//
// This interface is intentionally compatible with gomail.Sender so that the
// current implementation can delegate to gomail.Send. When the gomail
// dependency is replaced in the future, only the internal adapter needs to
// change — all callers of MessageSender remain unaffected.
type MessageSender interface {
	Send(from string, to []string, msg io.WriterTo) error
}

// renderedMessage is a message that has been rendered to its MIME
// representation and is ready for sending. It exposes only the operations
// needed by callers within this package: writing the MIME output and reading
// back header values (for logging and assertions).
//
// The concrete implementation currently wraps *gomail.Message, but that detail
// is hidden behind this interface so that the gomail type never leaks into
// public APIs or external callers.
type renderedMessage interface {
	io.WriterTo
	GetHeader(string) []string
}

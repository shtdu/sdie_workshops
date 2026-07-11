// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package mailer

import (
	"io"
	"strings"

	"code.gitea.io/gitea/modules/base"
	"code.gitea.io/gitea/modules/log"
	"code.gitea.io/gitea/modules/setting"

	"github.com/jaytaylor/html2text"
	"gopkg.in/gomail.v2"
)

// MessageSender sends an email message via the underlying transport (SMTP,
// sendmail, etc.). Implementations are responsible for the actual delivery.
//
// This interface is the boundary between Gitea's mail logic and the underlying
// MIME library. When the gomail dependency is replaced, only the adapter code
// in this file needs to change — all callers of MessageSender remain unaffected.
type MessageSender interface {
	Send(from string, to []string, msg io.WriterTo) error
}

// renderedMessage is a message that has been rendered to its MIME
// representation and is ready for sending. It exposes only the operations
// needed by callers within this package: writing the MIME output and reading
// back header values (for logging and assertions).
type renderedMessage interface {
	io.WriterTo
	GetHeader(string) []string
}

// ---------------------------------------------------------------------------
// gomail adapter
//
// Everything below this point uses gomail types directly. To replace gomail
// with a different library, rewrite only this section — the interfaces above
// and all callers outside this file stay the same.
// ---------------------------------------------------------------------------

// toGomailMessage builds the concrete gomail.Message from the Message fields.
// This is the only place that constructs gomail types.
func (m *Message) toGomailMessage() *gomail.Message {
	msg := gomail.NewMessage()
	msg.SetAddressHeader("From", m.FromAddress, m.FromDisplayName)
	msg.SetHeader("To", m.To)
	if m.ReplyTo != "" {
		msg.SetHeader("Reply-To", m.ReplyTo)
	}
	for header := range m.Headers {
		msg.SetHeader(header, m.Headers[header]...)
	}

	if len(setting.MailService.SubjectPrefix) > 0 {
		msg.SetHeader("Subject", setting.MailService.SubjectPrefix+" "+m.Subject)
	} else {
		msg.SetHeader("Subject", m.Subject)
	}
	msg.SetDateHeader("Date", m.Date)
	msg.SetHeader("X-Auto-Response-Suppress", "All")

	plainBody, err := html2text.FromString(m.Body)
	if err != nil || setting.MailService.SendAsPlainText {
		if strings.Contains(base.TruncateString(m.Body, 100), "<html>") {
			log.Warn("Mail contains HTML but configured to send as plain text.")
		}
		msg.SetBody("text/plain", plainBody)
	} else {
		msg.SetBody("text/plain", plainBody)
		msg.AddAlternative("text/html", m.Body)
	}

	if len(msg.GetHeader("Message-ID")) == 0 {
		msg.SetHeader("Message-ID", m.generateAutoMessageID())
	}
	return msg
}

// sendMail sends a single message via the given sender. It is the only
// function that calls gomail.Send.
func sendMail(sender MessageSender, msg *Message) error {
	return gomail.Send(sender, msg.toGomailMessage())
}

// SendWith sends a message synchronously using the provided sender.
// This is the public entry point for synchronous sending with a custom sender.
func SendWith(sender MessageSender, msg *Message) error {
	return sendMail(sender, msg)
}

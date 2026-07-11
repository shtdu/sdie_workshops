// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package mailer

import (
	"bytes"
	"io"
	"testing"
	"time"

	"code.gitea.io/gitea/modules/setting"

	"github.com/stretchr/testify/assert"
)

// --- Test setup ---

func setupCharTest() {
	setting.MailService = &setting.Mailer{
		From:            "noreply@gitea.com",
		FromName:        "Gitea",
		FromEmail:       "noreply@gitea.com",
		SendAsPlainText: false,
		SubjectPrefix:   "",
	}
	setting.Domain = "gitea.com"
}

var charTestDate = time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

// captureMIME renders the message and returns its full MIME output as a string.
func captureMIME(t *testing.T, msg io.WriterTo) string {
	t.Helper()
	var buf bytes.Buffer
	_, err := msg.WriteTo(&buf)
	assert.NoError(t, err)
	return buf.String()
}

// --- Capturing sender for send-path characterization ---

type capturingSender struct {
	from   string
	to     []string
	msgBuf bytes.Buffer
}

func (s *capturingSender) Send(from string, to []string, msg io.WriterTo) error {
	s.from = from
	s.to = to
	_, err := msg.WriteTo(&s.msgBuf)
	return err
}

// =====================================================================
// Message Construction Characterization Tests
// =====================================================================

func TestChar_PlainTextMessage(t *testing.T) {
	setupCharTest()
	setting.MailService.SendAsPlainText = true

	m := NewMessageFrom(
		"recipient@example.com",
		"Gitea",
		"noreply@gitea.com",
		"Test Subject",
		"<p>Hello World</p>",
	)
	m.Date = charTestDate

	rendered := m.ToMessage()

	// Inline assertions on key headers (deterministic)
	assert.Equal(t, []string{`"Gitea" <noreply@gitea.com>`}, rendered.GetHeader("From"))
	assert.Equal(t, []string{"recipient@example.com"}, rendered.GetHeader("To"))
	assert.Equal(t, []string{"Test Subject"}, rendered.GetHeader("Subject"))
	assert.Equal(t, []string{"All"}, rendered.GetHeader("X-Auto-Response-Suppress"))
	assert.Equal(t, []string{"Mon, 15 Jan 2024 10:30:00 +0000"}, rendered.GetHeader("Date"))

	// Message-ID auto-generated deterministically
	msgID := rendered.GetHeader("Message-ID")
	assert.Len(t, msgID, 1)
	assert.Contains(t, msgID[0], "autogen-")
	assert.Contains(t, msgID[0], "@gitea.com")

	// Semantic assertions on MIME output (header order is non-deterministic
	// in gomail due to Go map iteration, so we assert on presence, not order)
	mimeStr := captureMIME(t, rendered)
	assert.Contains(t, mimeStr, "Mime-Version: 1.0")
	assert.Contains(t, mimeStr, `From: "Gitea" <noreply@gitea.com>`)
	assert.Contains(t, mimeStr, "To: recipient@example.com")
	assert.Contains(t, mimeStr, "Subject: Test Subject")
	assert.Contains(t, mimeStr, "X-Auto-Response-Suppress: All")
	assert.Contains(t, mimeStr, "Mon, 15 Jan 2024 10:30:00 +0000")
	assert.Contains(t, mimeStr, "Content-Type: text/plain; charset=UTF-8")
	assert.Contains(t, mimeStr, "Content-Transfer-Encoding: quoted-printable")
	// html2text converts <p>Hello World</p> to "Hello World"
	assert.Contains(t, mimeStr, "Hello World")
	// Plain text mode should NOT produce multipart
	assert.NotContains(t, mimeStr, "multipart/")
}

func TestChar_HTMLMessage(t *testing.T) {
	setupCharTest()
	setting.MailService.SendAsPlainText = false

	m := NewMessageFrom(
		"recipient@example.com",
		"Gitea",
		"noreply@gitea.com",
		"HTML Subject",
		"<p>Hello <b>World</b></p>",
	)
	m.Date = charTestDate

	rendered := m.ToMessage()

	// Header assertions
	assert.Equal(t, []string{"recipient@example.com"}, rendered.GetHeader("To"))
	assert.Equal(t, []string{"HTML Subject"}, rendered.GetHeader("Subject"))

	// Semantic assertions on MIME output — multipart/alternative with both parts
	mimeStr := captureMIME(t, rendered)
	assert.Contains(t, mimeStr, "Content-Type: multipart/alternative;")
	// text/plain part (html2text converts <b> to markdown *bold*)
	assert.Contains(t, mimeStr, "Content-Type: text/plain; charset=UTF-8")
	assert.Contains(t, mimeStr, "Hello *World*")
	// text/html part (original body)
	assert.Contains(t, mimeStr, "Content-Type: text/html; charset=UTF-8")
	assert.Contains(t, mimeStr, "<p>Hello <b>World</b></p>")
}

func TestChar_SubjectPrefix(t *testing.T) {
	setupCharTest()
	setting.MailService.SubjectPrefix = "[Gitea]"

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "My Subject", "body")
	m.Date = charTestDate

	rendered := m.ToMessage()
	assert.Equal(t, []string{"[Gitea] My Subject"}, rendered.GetHeader("Subject"))
}

func TestChar_ReplyTo(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "Subject", "body")
	m.ReplyTo = "reply@example.com"
	m.Date = charTestDate

	rendered := m.ToMessage()
	assert.Equal(t, []string{"reply@example.com"}, rendered.GetHeader("Reply-To"))
}

func TestChar_CustomHeaders(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "Subject", "body")
	m.SetHeader("X-Custom", "custom-value")
	m.SetHeader("In-Reply-To", "<original@example.com>")
	m.Date = charTestDate

	rendered := m.ToMessage()
	assert.Equal(t, []string{"custom-value"}, rendered.GetHeader("X-Custom"))
	assert.Equal(t, []string{"<original@example.com>"}, rendered.GetHeader("In-Reply-To"))
}

func TestChar_MessageIDPreservation(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "Subject", "body")
	m.SetHeader("Message-ID", "<explicit@gitea.com>")
	m.Date = charTestDate

	rendered := m.ToMessage()
	assert.Equal(t, []string{"<explicit@gitea.com>"}, rendered.GetHeader("Message-ID"))
}

func TestChar_AutoMessageID(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "subject", "body")
	m.Date = charTestDate

	rendered := m.ToMessage()
	msgID := rendered.GetHeader("Message-ID")
	assert.Len(t, msgID, 1)
	// Deterministic: autogen-{date_ms}-{fnv64(to+subject+body)}@{domain}
	// date_ms for 2024-01-15 10:30:00 UTC = 1705314600000
	assert.Contains(t, msgID[0], "autogen-1705314600000-")
	assert.Contains(t, msgID[0], "@gitea.com")
}

func TestChar_EmptyFromDisplayName(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "", "noreply@gitea.com", "Subject", "body")
	m.Date = charTestDate

	rendered := m.ToMessage()
	// With empty display name, From header is just the bare address
	assert.Equal(t, []string{"noreply@gitea.com"}, rendered.GetHeader("From"))
}

// =====================================================================
// Send Path Characterization Tests
// =====================================================================

func TestChar_SendAddressExtraction(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("recipient@example.com", "Gitea", "noreply@gitea.com", "Subject", "<p>body</p>")
	m.Date = charTestDate
	m.SetHeader("Cc", "cc@example.com")
	m.SetHeader("Bcc", "bcc@example.com")

	sender := &capturingSender{}
	err := sendMail(sender, m)
	assert.NoError(t, err)

	// sendMail delegates to gomail.Send which extracts the from address
	// via mail.ParseAddress (strips display name)
	assert.Equal(t, "noreply@gitea.com", sender.from)

	// To + Cc + Bcc are collected, parsed and deduplicated
	assert.ElementsMatch(t,
		[]string{"recipient@example.com", "cc@example.com", "bcc@example.com"},
		sender.to,
	)
}

func TestChar_SendDisplayNameParsing(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom(
		"recipient@example.com",
		"Display Name",
		"actual.email@gitea.com",
		"Subject",
		"<p>body</p>",
	)
	m.Date = charTestDate

	sender := &capturingSender{}
	err := sendMail(sender, m)
	assert.NoError(t, err)

	// From header renders as "Display Name" <actual.email@gitea.com>
	// gomail.Send parses it to extract just the bare email address
	assert.Equal(t, "actual.email@gitea.com", sender.from)
}

func TestChar_SendDeduplication(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("dup@example.com", "Gitea", "noreply@gitea.com", "Subject", "<p>body</p>")
	m.Date = charTestDate
	// Same address in To and Cc — gomail deduplicates
	m.SetHeader("Cc", "dup@example.com")

	sender := &capturingSender{}
	err := sendMail(sender, m)
	assert.NoError(t, err)

	assert.Equal(t, []string{"dup@example.com"}, sender.to)
}

func TestChar_SendMIMEPassedToSender(t *testing.T) {
	setupCharTest()

	m := NewMessageFrom("r@example.com", "Gitea", "noreply@gitea.com", "Subject", "<p>body</p>")
	m.Date = charTestDate

	sender := &capturingSender{}
	err := sendMail(sender, m)
	assert.NoError(t, err)

	// The MIME content passed to sender must contain the rendered message
	mimeStr := sender.msgBuf.String()
	assert.Contains(t, mimeStr, `From: "Gitea" <noreply@gitea.com>`)
	assert.Contains(t, mimeStr, "To: r@example.com")
	assert.Contains(t, mimeStr, "Subject: Subject")
	assert.Contains(t, mimeStr, "Content-Type: multipart/alternative;")
	assert.Contains(t, mimeStr, "<p>body</p>")
}

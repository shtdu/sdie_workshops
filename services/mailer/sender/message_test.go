// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"code.gitea.io/gitea/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateMessageID(t *testing.T) {
	originalMailService := setting.MailService
	originalDomain := setting.Domain
	t.Cleanup(func() {
		setting.MailService = originalMailService
		setting.Domain = originalDomain
	})

	setting.MailService = &setting.Mailer{From: "test@gitea.com"}
	setting.Domain = "localhost"
	date := time.Date(2000, 1, 2, 3, 4, 5, 6, time.UTC)

	m := NewMessageFrom("", "display-name", "from-address", "subject", "body")
	m.Date = date
	assert.Equal(t, "<autogen-946782245000-41e8fc54a8ad3a3f@localhost>", m.GetHeader("Message-ID")[0])

	m = NewMessageFrom("a@b.com", "display-name", "from-address", "subject", "body")
	m.Date = date
	assert.Equal(t, "<autogen-946782245000-cc88ce3cfe9bd04f@localhost>", m.GetHeader("Message-ID")[0])

	m = NewMessageFrom("a@b.com", "display-name", "from-address", "subject", "body")
	m.SetHeader("Message-ID", "<msg-d@domain.com>")
	assert.Equal(t, "<msg-d@domain.com>", m.GetHeader("Message-ID")[0])
}

func TestMessageSerialization(t *testing.T) {
	originalMailService := setting.MailService
	originalDomain := setting.Domain
	t.Cleanup(func() {
		setting.MailService = originalMailService
		setting.Domain = originalDomain
	})

	setting.MailService = &setting.Mailer{SubjectPrefix: "[Gitea]"}
	setting.Domain = "localhost"

	m := NewMessageFrom("to@example.com", "Sender Name", "from@example.com", "subject", "<p>Hello</p>")
	m.Date = time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	m.ReplyTo = "reply@example.com"
	m.SetHeader("X-Test", "one", "two")

	assert.Equal(t, []string{"to@example.com"}, m.GetHeader("To"))
	assert.Equal(t, []string{"reply@example.com"}, m.GetHeader("Reply-To"))
	assert.Equal(t, []string{"[Gitea] subject"}, m.GetHeader("Subject"))
	assert.Equal(t, []string{"one", "two"}, m.GetHeader("X-Test"))
	assert.Equal(t, []string{"All"}, m.GetHeader("X-Auto-Response-Suppress"))

	var output bytes.Buffer
	_, err := m.WriteTo(&output)
	require.NoError(t, err)
	assert.Contains(t, output.String(), "Content-Type: multipart/alternative")
	assert.Contains(t, output.String(), "<p>Hello</p>")

	setting.MailService.SendAsPlainText = true
	output.Reset()
	_, err = m.WriteTo(&output)
	require.NoError(t, err)
	assert.NotContains(t, output.String(), "multipart/alternative")
	assert.True(t, strings.Contains(output.String(), "Content-Type: text/plain"))
}

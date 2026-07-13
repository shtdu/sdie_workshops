// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"bytes"
	"io"
	"net/smtp"
	"testing"

	"code.gitea.io/gitea/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingSender struct {
	from string
	to   []string
	body string
}

func (s *recordingSender) Send(from string, to []string, msg io.WriterTo) error {
	s.from = from
	s.to = to
	var output bytes.Buffer
	_, err := msg.WriteTo(&output)
	s.body = output.String()
	return err
}

func TestSend(t *testing.T) {
	originalMailService := setting.MailService
	t.Cleanup(func() {
		setting.MailService = originalMailService
	})

	recorder := &recordingSender{}
	setting.MailService = nil
	require.NoError(t, Send(recorder, NewMessageFrom("to@example.com", "", "from@example.com", "subject", "body")))
	assert.Empty(t, recorder.from)

	setting.MailService = &setting.Mailer{}
	require.NoError(t, Send(recorder, NewMessageFrom("to@example.com", "", "from@example.com", "subject", "body")))
	assert.Equal(t, "from@example.com", recorder.from)
	assert.Equal(t, []string{"to@example.com"}, recorder.to)
	assert.Contains(t, recorder.body, "Subject: subject")
	assert.Contains(t, recorder.body, "body")
}

func TestLoginAuth(t *testing.T) {
	auth := LoginAuth("user", "password")
	proto, initial, err := auth.Start(&smtp.ServerInfo{})
	require.NoError(t, err)
	assert.Equal(t, "LOGIN", proto)
	assert.Empty(t, initial)

	response, err := auth.Next([]byte("Username:"), true)
	require.NoError(t, err)
	assert.Equal(t, []byte("user"), response)

	response, err = auth.Next([]byte("Password:"), true)
	require.NoError(t, err)
	assert.Equal(t, []byte("password"), response)

	_, err = auth.Next([]byte("Unexpected:"), true)
	assert.EqualError(t, err, "unknown fromServer: Unexpected:")

	response, err = auth.Next(nil, false)
	require.NoError(t, err)
	assert.Nil(t, response)
}

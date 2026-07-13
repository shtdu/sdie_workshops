// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"io"

	"code.gitea.io/gitea/modules/log"
	"code.gitea.io/gitea/modules/setting"

	"gopkg.in/gomail.v2"
)

type Sender interface {
	Send(from string, to []string, msg io.WriterTo) error
}

var Send = send

func send(sender Sender, msgs ...*Message) error {
	if setting.MailService == nil {
		log.Error("Mailer: Send is being invoked but mail service hasn't been initialized")
		return nil
	}
	goMsgs := make([]*gomail.Message, 0, len(msgs))
	for _, msg := range msgs {
		goMsgs = append(goMsgs, msg.toMessage())
	}
	return gomail.Send(sender, goMsgs...)
}

// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetStatusInfoList(t *testing.T) {
	assert.Equal(t, []StatusInfo{
		{Status: int(StatusSuccess), DisplayedStatus: StatusSuccess.String()},
		{Status: int(StatusFailure), DisplayedStatus: StatusFailure.String()},
		{Status: int(StatusCancelled), DisplayedStatus: StatusCancelled.String()},
		{Status: int(StatusSkipped), DisplayedStatus: StatusSkipped.String()},
		{Status: int(StatusWaiting), DisplayedStatus: StatusWaiting.String()},
		{Status: int(StatusRunning), DisplayedStatus: StatusRunning.String()},
		{Status: int(StatusBlocked), DisplayedStatus: StatusBlocked.String()},
	}, GetStatusInfoList(context.Background()))
}

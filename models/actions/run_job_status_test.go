// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAggregateJobStatus(t *testing.T) {
	tests := []struct {
		name     string
		statuses []Status
		expected Status
	}{
		{name: "empty", expected: StatusUnknown},
		{name: "unknown", statuses: []Status{StatusUnknown}, expected: StatusUnknown},
		{name: "success", statuses: []Status{StatusSuccess}, expected: StatusSuccess},
		{name: "failure", statuses: []Status{StatusFailure}, expected: StatusFailure},
		{name: "cancelled", statuses: []Status{StatusCancelled}, expected: StatusCancelled},
		{name: "skipped", statuses: []Status{StatusSkipped}, expected: StatusSkipped},
		{name: "waiting", statuses: []Status{StatusWaiting}, expected: StatusWaiting},
		{name: "running", statuses: []Status{StatusRunning}, expected: StatusRunning},
		{name: "blocked", statuses: []Status{StatusBlocked}, expected: StatusBlocked},
		{name: "success and skipped", statuses: []Status{StatusSuccess, StatusSkipped}, expected: StatusSuccess},
		{name: "all skipped", statuses: []Status{StatusSkipped, StatusSkipped}, expected: StatusSkipped},
		{name: "cancelled over failure", statuses: []Status{StatusFailure, StatusCancelled}, expected: StatusCancelled},
		{name: "running over terminal statuses", statuses: []Status{StatusFailure, StatusCancelled, StatusRunning}, expected: StatusRunning},
		{name: "waiting over terminal statuses", statuses: []Status{StatusFailure, StatusCancelled, StatusWaiting}, expected: StatusWaiting},
		{name: "blocked over terminal statuses", statuses: []Status{StatusFailure, StatusCancelled, StatusBlocked}, expected: StatusBlocked},
		{name: "running over waiting and blocked", statuses: []Status{StatusBlocked, StatusWaiting, StatusRunning}, expected: StatusRunning},
		{name: "waiting over blocked", statuses: []Status{StatusBlocked, StatusWaiting}, expected: StatusWaiting},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			jobs := make([]*ActionRunJob, 0, len(test.statuses))
			for _, status := range test.statuses {
				jobs = append(jobs, &ActionRunJob{Status: status})
			}

			assert.Equal(t, test.expected, aggregateJobStatus(jobs))
		})
	}
}

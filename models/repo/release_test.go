// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"testing"

	"code.gitea.io/gitea/models/db"
	"code.gitea.io/gitea/models/unittest"
	"code.gitea.io/gitea/modules/optional"

	"github.com/stretchr/testify/assert"
)

func TestMigrate_InsertReleases(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	a := &Attachment{
		UUID: "a0eebc91-9c0c-4ef7-bb6e-6bb9bd380a12",
	}
	r := &Release{
		Attachments: []*Attachment{a},
	}

	err := InsertReleases(db.DefaultContext, r)
	assert.NoError(t, err)
}

func TestFindReleasesByKeyword(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	releases, total, err := db.FindAndCount[Release](db.DefaultContext, FindReleasesOptions{
		ListOptions:   db.ListOptions{Page: 1, PageSize: 1},
		RepoID:        1,
		IncludeDrafts: true,
		IncludeTags:   true,
		Keyword:       "v1",
		HasSha1:       optional.Some(true),
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 2, total)
	if assert.Len(t, releases, 1) {
		assert.EqualValues(t, 1, releases[0].RepoID)
	}
}

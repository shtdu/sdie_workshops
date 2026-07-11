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

func TestFindReleasesOptions(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	testCases := []struct {
		name     string
		keyword  string
		expected []string
	}{
		{name: "empty keyword", expected: []string{"v1.0", "delete-tag", "v1.1"}},
		{name: "matching keyword", keyword: "v1", expected: []string{"v1.0", "v1.1"}},
		{name: "different case", keyword: "DELETE", expected: []string{"delete-tag"}},
		{name: "no match", keyword: "missing", expected: []string{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			releases, count, err := db.FindAndCount[Release](db.DefaultContext, FindReleasesOptions{
				ListOptions:   db.ListOptionsAll,
				RepoID:        1,
				IncludeDrafts: true,
				IncludeTags:   true,
				HasSha1:       optional.Some(true),
				Keyword:       testCase.keyword,
			})
			assert.NoError(t, err)

			tagNames := make([]string, 0, len(releases))
			for _, release := range releases {
				tagNames = append(tagNames, release.TagName)
			}
			assert.Equal(t, testCase.expected, tagNames)
			assert.EqualValues(t, len(testCase.expected), count)
		})
	}
}

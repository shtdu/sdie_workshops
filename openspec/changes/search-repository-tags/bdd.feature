Feature: Repository tags page search
  The repository tags page should let users narrow a long tags list by tag name
  while preserving the existing tags page behavior, permissions, and pagination.

  Background:
    Given a user can read repository "user2/repo1"
    And the repository tags page contains tags "v1.0", "delete-tag", and "v1.1"

  Scenario: Search by an existing tag name fragment
    When the user opens "/user2/repo1/tags?q=delete"
    Then the page shows exactly one tag row
    And the tag row text is "delete-tag"
    And the search input value is "delete"

  Scenario: Search keeps pagination scoped to the keyword
    Given the repository release tag page size is 1
    When the user opens "/user2/repo1/tags?q=v1"
    Then the page shows one tag row on the first page
    And the pagination link for page 2 contains "q=v1"

  Scenario: Search with no matching tags
    When the user opens "/user2/repo1/tags?q=missing-tag"
    Then the page shows zero tag rows
    And the page shows the localized tag-specific "No matching tags found." message
    And the search input value is "missing-tag"

  Scenario: Empty search keeps the original tags list
    When the user opens "/user2/repo1/tags"
    Then the page shows the original tag rows "v1.0", "delete-tag", and "v1.1"

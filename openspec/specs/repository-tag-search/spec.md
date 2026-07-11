# repository-tag-search Specification

## Purpose
Define repository tag discovery by name so users can narrow large tag lists
without changing tag visibility, ordering, or authorization behavior.

## Requirements
### Requirement: Search repository tags by name
The system SHALL let a user filter the repository Tags page by a
case-insensitive substring of the tag name. Search SHALL preserve the existing
tag ordering, visibility, and authorization behavior.

#### Scenario: Browse tags without a query
- **GIVEN** a repository has multiple visible tags
- **WHEN** a user opens the Tags page without a search query
- **THEN** the system shows the same tags in the same order as before search was introduced

#### Scenario: Find tags with a matching keyword
- **GIVEN** some tag names contain the exact-case substring `release`
- **WHEN** a user searches the Tags page for `release`
- **THEN** the system shows only tag names containing that substring

#### Scenario: Match a keyword with different letter case
- **GIVEN** a visible tag is named `Release-Candidate`
- **WHEN** a user searches the Tags page for `release-candidate`
- **THEN** the system includes `Release-Candidate` in the results

#### Scenario: Search with no matching tag
- **GIVEN** no visible tag name contains the submitted keyword
- **WHEN** a user submits that keyword on the Tags page
- **THEN** the system returns a successful Tags page with no tag rows
- **AND** the submitted keyword remains visible in the search field

### Requirement: Preserve tag search across pagination
The system SHALL calculate Tags page navigation from the filtered tag count and
SHALL carry the active keyword in pagination links.

#### Scenario: Navigate filtered tag results
- **GIVEN** a tag-name query has more matching results than one result page can display
- **WHEN** the user follows a pagination link
- **THEN** the next page contains only results matching the same keyword
- **AND** the search field retains that keyword

# Spec Delta

## MODIFIED Requirements

### Requirement: Create a page
Any signed-in user SHALL be able to create a page with a title and a body in the current household. Titles SHALL be
unique within a household ignoring case and surrounding whitespace, and SHALL NOT be empty.

#### Scenario: New page
- **WHEN** a user creates a page with an unused title and a body
- **THEN** the page exists, is shown to them, and records them as its creator

#### Scenario: Title already used
- **WHEN** a user creates a page whose title matches an existing page's of the same household ignoring case and
  surrounding whitespace
- **THEN** the system refuses and links to the existing page

#### Scenario: Title used in another household
- **WHEN** a user creates a page "Boiler" in "Flat" and "Lake house" already has a page "Boiler"
- **THEN** the page is created in "Flat"

#### Scenario: Empty title
- **WHEN** a user creates a page with an empty or whitespace-only title
- **THEN** the system refuses and asks for a title

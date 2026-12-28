# Spec Delta

## Purpose

Lets one installation hold several households, so that a person who belongs to more than one home uses a single
account for all of them and switches between them, while each household's content stays visible only to its members.

## ADDED Requirements

### Requirement: Content belongs to one household
Every page with its history, stock row, product suggestion, location, shopping entry and remembered shop SHALL belong
to exactly one household. A user SHALL see and change only the content of the household they are in, the current
household.

#### Scenario: Pages of another household
- **WHEN** households "Flat" and "Lake house" each have pages, and a member of both opens the home page of "Flat"
- **THEN** only the pages of "Flat" are listed

#### Scenario: Search stays in the household
- **WHEN** "Lake house" has a page "Boiler" and a user searches "boiler" in "Flat"
- **THEN** that page is not among the results

#### Scenario: Stock and locations stay in the household
- **WHEN** "Lake house" has "Pasta" in Pantry in the location "Cellar" and a user opens Pantry and the locations in
  "Flat"
- **THEN** neither lists "Pasta", and "Cellar" is not among the locations

#### Scenario: Shopping list stays in the household
- **WHEN** a user adds "Milk" to the shopping list in "Lake house"
- **THEN** the shopping list of "Flat" doesn't have it, and its suggestions and remembered shops don't come from
  "Lake house"

#### Scenario: Pantry check stays in the household
- **WHEN** a recipe in "Flat" needs flour and only "Lake house" has flour in Pantry
- **THEN** the pantry check reports flour as missing

#### Scenario: Links stay in the household
- **WHEN** a page in "Flat" links `[[Boiler]]` and only "Lake house" has a page "Boiler"
- **THEN** the link is shown as missing, and following it creates "Boiler" in "Flat"

#### Scenario: Deleted pages stay in the household
- **WHEN** a page was deleted in "Lake house" and a user opens the deleted pages in "Flat"
- **THEN** that page is not listed

### Requirement: Only members reach a household
A user SHALL reach only the households they are a member of. Opening any page or address of another household, or of
one that doesn't exist, SHALL answer "not found" and change nothing.

#### Scenario: Not a member
- **WHEN** a user who is not a member of "Lake house" opens one of its pages, sections or the shopping list
- **THEN** they get "not found"

#### Scenario: Changing another household
- **WHEN** a user who is not a member of "Lake house" sends a change to one of its pages, rows or shopping entries
- **THEN** they get "not found" and nothing changes

#### Scenario: Removed member
- **WHEN** a user is removed from "Lake house" while signed in
- **THEN** their next request to "Lake house" gets "not found"

### Requirement: Addresses name the household
Every address of a household's content SHALL name the household, so that a link or bookmark always opens the same
household's content, whatever household the user used last. An address of such content that doesn't name a household
SHALL lead to the same page in the user's last used household.

#### Scenario: Link from another household
- **WHEN** a user whose last used household is "Flat" opens a link to a page of "Lake house"
- **THEN** that page of "Lake house" opens

#### Scenario: Address without a household
- **WHEN** a user whose last used household is "Flat" opens the pantry's address without a household, such as an old
  bookmark
- **THEN** the pantry of "Flat" opens

### Requirement: Last used household
The household a user last opened content of SHALL be their last used household. Signing in, and opening the root
address, SHALL lead to its home page. When there is none, or the user is no longer a member of it, they SHALL lead to
the first of the user's households by name.

#### Scenario: Back to the last household
- **WHEN** a member of "Flat" and "Lake house" last opened a page of "Lake house" and signs in again
- **THEN** the home page of "Lake house" opens

#### Scenario: No longer a member
- **WHEN** a user's last used household is "Lake house" and they have been removed from it
- **THEN** signing in leads to the home page of their first other household by name

### Requirement: No household
A signed-in user who is a member of no household SHALL see a page saying so, which tells them to ask whoever runs the
installation, and SHALL still be able to reach their account page and sign out.

#### Scenario: Signed in with no household
- **WHEN** a user who is a member of no household signs in
- **THEN** they see that they belong to no household yet, with their account page and sign-out still at hand

### Requirement: Switch household
A user who is a member of more than one household SHALL see the current household's name in the header on every
screen size, and SHALL be able to switch from it to the home page of any of their other households. A user with one
household SHALL see no switch.

#### Scenario: Switching
- **WHEN** a member of "Flat" and "Lake house" is in "Flat" and chooses "Lake house" in the header
- **THEN** the home page of "Lake house" opens and "Lake house" becomes their last used household

#### Scenario: One household
- **WHEN** a member of only "Flat" opens any page
- **THEN** the header shows no household switch

#### Scenario: Switch on a phone
- **WHEN** a member of two households opens hausbuch on a phone
- **THEN** the current household's name and the switch are in the header and usable without zooming

### Requirement: Households managed from the command line
The binary SHALL provide `household` commands to add a household with a name, list the households with their members,
rename a household, add an account to a household and remove one from it. They SHALL work while the server is running.
Households SHALL NOT be managed in the web interface. Names SHALL NOT be empty and SHALL be unique ignoring case and
surrounding whitespace.

#### Scenario: Add a household
- **WHEN** `household add` is run with an unused name
- **THEN** the household exists with no members, and the command prints its name

#### Scenario: Name already used
- **WHEN** `household add` or `household rename` is run with a name that matches another household's ignoring case
- **THEN** the command fails, says the name is taken, and changes nothing

#### Scenario: List households
- **WHEN** `household list` is run
- **THEN** it shows every household's name and the usernames of its members

#### Scenario: Rename a household
- **WHEN** `household rename` is run for "Lake house" with the name "Lake"
- **THEN** its members see "Lake" in the header, and its addresses keep working

#### Scenario: Add a member
- **WHEN** `household add-member` is run for "Lake house" and an existing username
- **THEN** that user can open "Lake house" and switch to it

#### Scenario: Remove a member
- **WHEN** `household remove-member` is run for "Lake house" and one of its members
- **THEN** that user can no longer reach "Lake house", and their past edits there still show their name

#### Scenario: Unknown household or account
- **WHEN** a `household` command names a household or a username that doesn't exist
- **THEN** the command fails, says which one is unknown, and changes nothing

### Requirement: Upgrading keeps the content in one household
Upgrading an installation from a release without households SHALL put all its content into one household named
"Home", with every existing account as a member, so that every user finds what they had.

#### Scenario: Upgrade
- **WHEN** an installation with pages, stock and a shopping list is upgraded
- **THEN** it has one household "Home" holding all of them, every account is a member of it, and no switch is shown

### Requirement: Expiry summary across households
A user's daily expiry summary SHALL list the expired and expiring rows of every household they are a member of, in
the sections they chose. When they are a member of more than one household, each row SHALL name its household.
Choosing the notification SHALL open the home page of their last used household.

#### Scenario: Two households
- **WHEN** a member of "Flat" and "Lake house" has "Yogurt" expired in Pantry of "Flat" and "Batteries" expiring in
  Supplies of "Lake house"
- **THEN** their summary lists both, each with its section and household

#### Scenario: One household
- **WHEN** a member of only "Flat" gets a summary
- **THEN** its rows name their section and no household

#### Scenario: Removed from a household
- **WHEN** a user is removed from "Lake house"
- **THEN** their next summaries list no rows of "Lake house"

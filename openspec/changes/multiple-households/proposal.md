# Proposal

## Why

One installation holds exactly one household today. Someone who belongs to more than one home, such as their own and
one shared with relatives, needs a separate installation for each: another address, account, password or passkey,
Home Screen icon and set of notifications. Letting one installation hold several households, with a switch between
them, gives each person a single account for all their homes. It also makes it possible to merge separate
installations later.

## What Changes

- An installation holds one or more **households**, each with a name and its members. Every page, page revision,
  stock row, product suggestion, location, shopping entry and shop memory belongs to exactly one household.
- What a user sees and changes is always one household's: the home page, pages and their history, links between
  pages, deleted pages, search, stock sections, locations, the shopping list and the recipe pantry check. Page titles
  are unique within a household, not across the installation.
- **BREAKING** (URLs): every household page's address names its household, as `/h/<id>/...`. An address without it,
  such as an old bookmark or the Home Screen icon, leads to the same page in the user's last used household.
- A user who belongs to more than one household sees the current household's name in the header and can switch to
  another. Signing in, or opening `/`, leads to the household they last used.
- Opening a household the user does not belong to answers "not found", as if it didn't exist.
- New `household` commands in the binary: add a household, list households with their members, rename one, add a
  member and remove a member. Households are never managed in the web interface.
- When an installation has exactly one household, `user add` makes the new account a member of it, so single-household
  installations are managed as before.
- Upgrading puts all the existing content into one household named "Home", with every existing account as a member.
- The daily expiry summary covers every household the user belongs to. When there is more than one, each row names
  its household.
- **BREAKING** (database): the migration rebuilds the tables whose uniqueness now depends on the household, so a
  previous release can't open the upgraded database. The copy made before a schema change is the way back.

## Out of scope

- Importing another installation's database as a new household, and merging accounts by username. This is a separate,
  later change.
- Deleting a household, and moving pages or stock between households.
- Settings per household: the lead times (`HAUSBUCH_*_LEAD_DAYS`) and the time zone stay installation-wide.
- Household management, invitations or roles in the web interface. Every member of a household can do everything in
  it.
- Notification choices (time, sections) per household. They stay per user.
- Search across households.

## Capabilities

### New Capabilities

- `households`: households and their members, the commands that manage them, which household a request is about, the
  switch in the header, the last used household, and the expiry summary across households.

### Modified Capabilities

- `wiki-pages`: titles are unique within a household.
- `expiry-warnings`: the home page's box lists the current household's rows.
- `user-accounts`: `user add` joins the only household when there is just one, and the account commands sit beside
  the new `household` ones.

What stays within the current household in search, stock, locations, the shopping list and the pantry check is stated
once, in `households`, instead of in each of those capabilities.

## Impact

- Database: a new migration adds the `household` and `household_member` tables and a household column to `page`,
  `stock_item`, `stock_product`, `shopping_entry` and `shopping_product`. It rebuilds `page`, `page_alias`,
  `stock_product` and `shopping_product` for their new keys, and adds the user's last used household.
- `internal/page`, `internal/stock`, `internal/search`: every query takes a household.
- `internal/web`: household routes move under `/h/{household}/`, behind a membership check. Account, sign-in, sign-out,
  notification and passkey routes stay where they are. Templates build links with the household. The header gets the
  switch. Markdown links resolve within the household.
- `internal/push`: the summary gathers the warnings of every household the user belongs to.
- `cmd/hausbuch`: the `household` commands. `user add` joins the only household.
- README: the `household` commands, and what upgrading does.
- This change touches what the summary says, which the not yet archived `web-push-notifications` change defines.
  Archive that change first.

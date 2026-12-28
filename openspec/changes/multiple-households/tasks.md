# Tasks

## 1. Schema

- [ ] 1.1 Add the migration from design.md (`household`, `household_member`, `app_user.last_household_id`, the
  rebuilt content tables with `household_id` and their new keys, household 1 "Home" with every account as a member),
  without goose's transaction and with foreign keys off during the rebuild; verify a migration test that fills every
  table on the previous schema, migrates, and finds the same row counts, ids, revisions, aliases, links, FTS results
  and `push_told` rows, every row in household 1, every account a member, and a clean `foreign_key_check`
- [ ] 1.2 Verify the migration's Down with a throwaway test that goes up and down on a filled database

## 2. Households and their commands

- [ ] 2.1 Add `internal/household` with a store for adding, listing, renaming, members, membership checks, the user's
  households and the last used one, names keyed as page titles are; verify store tests for unique names ignoring case
  and surrounding whitespace, empty names refused, and the last used household falling back to the first by name when
  it is unset or the user is no longer a member
- [ ] 2.2 Add the `household add`, `list`, `rename`, `add-member` and `remove-member` commands; verify command tests for
  every scenario of "Households managed from the command line"
- [ ] 2.3 Make `user add` join the only household when there is exactly one and say so, and say to add the account to a
  household otherwise; verify command tests for "Add an account with one household" and "Add an account with several
  households"
- [ ] 2.4 Document the `household` commands, what `user add` does with households, and what upgrading does in the
  README; verify the documented commands run as written against a local build

## 3. Stores take the household

- [ ] 3.1 Give every content method of `page.Store` and `search` a household and filter every query on it, including
  look-ups by id, aliases, backlinks and the FTS join; verify store tests that two households can each have a page
  "Boiler", that another household's page id, alias, backlink and search hit are not found, and the wiki-pages
  scenario "Title used in another household"
- [ ] 3.2 Do the same for `stock.Store`: sections, rows, suggestions, locations, recipe matching, shopping entries and
  remembered shops; verify store tests that another household's row and entry ids are not found and that suggestions,
  locations, shops and the pantry check don't cross households
- [ ] 3.3 Make `Warnings` take a list of households and return each item's household; verify a store test with rows
  in two households

## 4. Web

- [ ] 4.1 Serve household routes under `/h/{household}/` behind the membership handler (404 for unknown or not a
  member, the household in the context, the last used household updated), with account, sign-in, sign-out, static
  and health routes left where they are; verify web tests for "Not a member", "Changing another household",
  "Removed member" and "Link from another household"
- [ ] 4.2 Redirect `/` and sign-in to the last used household, `307` other unprefixed signed-in paths to it, and show
  the "no household" page when there is none; verify web tests for "Back to the last household", "No longer a member",
  "Address without a household", "Signed in with no household" and a POST without a prefix landing in the last used
  household
- [ ] 4.3 Pass the household to every store call, give the layout `.Base`, and write every household link, form action,
  `hx-*` URL and redirect with it, including the `[[Title]]` resolver and the static scripts that build URLs; verify the
  scenarios of "Content belongs to one household" and "Another household's rows" as web tests, and a template test that
  renders every page in household 2 and finds no household link without the prefix
- [ ] 4.4 Run every signed-in route as a member of one household against another household's ids, and check that each
  answers 404 and changes nothing; verify the test fails when one store filter is removed by hand
- [ ] 4.5 Add the household switch to the header for users with more than one household; verify web tests for
  "Switching" and "One household", and check it in a browser at phone, tablet and desktop width, on a household page
  and on the account page

## 5. Summary across households

- [ ] 5.1 Make the notifier read the warnings of every household with a subscribed member and give each user those of
  their own households, naming the household only when they have more than one; verify push tests for "Two
  households", "One household" and "Removed from a household", and that opening the notification still goes to `/`

## 6. Integration

- [ ] 6.1 Run `make check` green, and in a browser upgrade a copy of a filled database:
  check the content is in "Home", old addresses redirect, then add a second household with `household add` and
  `add-member` and switch between the two

## Workflow follow-up

- Archive `web-push-notifications` before archiving this change, because this one changes what its summary says.
- Importing another installation's database as a household is the next change.

# Design

## Context

Everything sits in one SQLite database. Content tables (`page`, `page_revision`, `page_alias`, `page_link`,
`page_fts`, `stock_item`, `stock_product`, `shopping_entry`, `shopping_product`) have no notion of a household, and
some uniqueness rests on that: `page.title_key` is `UNIQUE`, `page_alias` is keyed by `title_key`, `stock_product` by
`(section, name_key)` and `shopping_product` by `name_key`. The connection runs with `foreign_keys(1)`. `page` is
referenced with `ON DELETE CASCADE` by revisions, aliases and links, and `stock_item` by `push_told`.

`internal/web` has one signed-in mux behind `requireSession`. Templates and handlers build absolute links such as
`/pages/42` and `/stock/pantry`. The `[[Title]]` resolver is a closure in `internal/web/pages.go`. The daily summary
(`internal/push`) reads `stock.Store.Warnings` once for the whole installation.

## Goals / Non-Goals

**Goals:**
- Make it impossible for a household-scoped handler to read or write another household's rows by forgetting a
  filter: the compiler and one middleware must catch it, not code review.
- Leave single-household installations looking and working as before.

**Non-Goals:**
- Per-household configuration, and household data in the session.

## Decisions

### The household is in the path, not in the session

Household content is served under `/h/{household}/` followed by today's paths, for example `/h/3/pages/42`. The id
is the numeric `household.id`, so renaming keeps addresses valid.

The alternative was a "current household" kept in the session. It needs no change to links, but two tabs of the same
browser share it. A form in a tab opened before a switch in another tab would then add stock or pages to the wrong
household, and a link from a notification or a bookmark would depend on what the user did last. With the household in
the path, every request says which household it is about, and the only state is the last used household, which is
used just for unprefixed addresses.

A `household` handler wraps the existing household mux:
1. It parses `/h/{id}/` and checks membership with one query (`household_member`). If the household is unknown or the
   user is not a member, it answers 404, the same as for an unknown page.
2. It strips the prefix and puts the household (id, name) in the request context.
3. It updates `app_user.last_household_id` when it differs, so most requests write nothing.

Routes that aren't about a household stay where they are: sign-in, sign-in links, sign-out, `/account/...`
(password, passkeys, notifications), `/static/`, `/sw.js` and `/healthz`. `/` redirects to `/h/{last}/`. Any other
signed-in path, such as an old bookmark, gets a `307` to `/h/{last}` followed by the same path. `307` keeps the method,
so a form posted from a page loaded before the upgrade still lands where it would have. With no household,
`/` and the fallback show the "no household" page.

Templates get the prefix as a field of the layout data (`.Base`, for example `/h/3`), and every household link is
written as `{{.Base}}/pages/...`. Handlers redirect with the same prefix. The few static scripts that build URLs read
the prefix from an attribute of the page instead of hard-coding paths.

### Stores take the household as an argument

Every content method of `page.Store`, `stock.Store` and `search` takes `household int64` right after `ctx`, and
every query filters on it, including look-ups by id (`WHERE id = ? AND household_id = ?`). An id of another household
then gives the same "not found" as a missing one. Changing the signatures makes the compiler list every call site, so
none is missed. Handlers take the household only from the context the middleware filled. A per-household store value
was considered, but it hides the argument and makes the summary's cross-household query awkward.

The `[[Title]]` resolver, backlinks, aliases, the pantry check, locations, suggestions and remembered shops are all
scoped through these same methods.

### Schema

The new migration creates:
- `household(id INTEGER PRIMARY KEY AUTOINCREMENT, name, name_key UNIQUE)`, so an id is never reused, as for pages;
- `household_member(household_id, user_id, PRIMARY KEY (household_id, user_id))`, with cascades on both;
- `app_user.last_household_id`, nullable and set to `NULL` when that household goes away;
- `household_id INTEGER NOT NULL REFERENCES household(id)` on `page`, `stock_item`, `stock_product`,
  `shopping_entry` and `shopping_product`.

The keys become `page UNIQUE(household_id, title_key)`, `page_alias PRIMARY KEY(household_id, title_key)`,
`stock_product PRIMARY KEY(household_id, section, name_key)` and `shopping_product PRIMARY KEY(household_id,
name_key)`. `page_revision`, `page_link` and `page_fts` hang off `page` and inherit its household. Search joins
`page_fts` to `page` on the household. `push_told`, sessions, passkeys and push subscriptions stay per user.

Changing a key means rebuilding the table. With foreign keys on, dropping `page` would cascade into its revisions, so
the migration runs without goose's transaction (`-- +goose NO TRANSACTION`). It sets `PRAGMA foreign_keys = OFF`,
rebuilds inside its own `BEGIN … COMMIT`, runs `PRAGMA foreign_key_check`, and turns foreign keys back on. It inserts
household 1 "Home", makes every `app_user` a member, and writes `household_id = 1` on every row. The tables that only
gain a column (`stock_item`, `shopping_entry`) get it through a rebuild too, because SQLite refuses `ADD COLUMN ...
REFERENCES` with a non-null default while foreign keys are on. Rebuilding everything the same way is simpler than
mixing the two. Ids are copied as they are, so `page_fts` rowids, bookmarks and `push_told` stay valid.

Like `00007`, this leaves a database the previous release can't use. The copy made before a schema change covers it.

### Commands

`household add <name>`, `household list`, `household rename <name> <new name>`, `household add-member <name>
<username>` and `household remove-member <name> <username>`. Households are named rather than numbered on the
command line, because names are unique and that's what whoever runs it sees. They live in `cmd/hausbuch/household.go`
next to `user.go`, on a small `household.Store` in a new `internal/household` package that the web middleware uses
too. `user add` calls it to join the only household when there is exactly one, and says so in its output.

### Switch in the header

The layout gets the user's households (one query per page, at most a handful of rows) and the current one. With more
than one, the header shows the current name as a `<details>` menu whose entries are links to `/h/{id}/`. It needs no
script and follows the header's existing responsive rules. Account pages show the last used household as current.

### Summary across households

`stock.Store.Warnings` takes a list of households and returns the household id and name with each item. The notifier
collects every household that has at least one member with a subscription, reads their warnings once, and gives each
user the rows of their own households. The household name goes into the row's text only when the user has more than
one household. The notification still opens `/`, which redirects to the last used household.

## Risks / Trade-offs

- [A query misses the household filter and leaks another household's rows] → The signature change forces every call
  site to pass a household. A web test, run for every household route, signs in as a member of household A and checks
  that each address of household B gets 404. Store tests check that look-ups by id of another household's rows find
  nothing.
- [The rebuild migration corrupts or drops rows] → It runs on a copy made just before. A migration test fills every
  table on the previous schema, migrates, and compares row counts, ids, revisions, aliases, FTS results and push state.
  It also checks that `foreign_key_check` is clean.
- [Absolute links missed in templates or scripts keep pointing at unprefixed paths] → They still work, because of the
  `307` fallback, but they go to the last used household. A template test renders every page in a second household
  and fails on any `href`, `action` or `hx-*` that starts with `/` but neither with the prefix nor with an account or
  static path.
- [Extra queries per request: membership, households for the header] → Both read primary-key rows of tiny tables,
  which costs nothing measurable at household scale.
- [The layout data gets bigger] → `.Base` and the household list go into one shared struct that every page's data
  embeds, which is what the layout already uses for the user.

## Migration Plan

Upgrading runs the migration at start, after the automatic copy. Nothing needs configuring: an upgraded installation
has one household, "Home", and looks as before except that addresses now carry `/h/1/`. Old bookmarks and Home Screen
icons follow the fallback. Going back means running the previous release on the copy made before the upgrade, as the
README's "Running a previous release" says.

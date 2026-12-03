# Design

## Context

`user.Store.Authenticate` owns the username + address lock: one `sign_in_failure` row per (username, address), read
and written in one transaction after the password is checked. Unknown usernames are hashed against a dummy hash for
timing and leave no row. The address key (IPv4, or the IPv6 /64) is computed in `internal/web/address.go`
(`addressKey`) and passed to `Authenticate` as a string. Stale rows are removed by `DeleteStaleFailures`, called by the
daily clean-up in `cmd/hausbuch/main.go`.

## Goals / Non-Goals

**Goals:**
- An exact "20 failures within the last hour" count, not an approximation that a burst across a window boundary can
  slip through.
- A locked address costs no password hash.

**Non-Goals:**
- Any change to how the username + address lock counts or what it stores.

## Decisions

**Two new tables.** `sign_in_address_failure (address, failed_at)`, one row per failure, and
`sign_in_address_lock (address PRIMARY KEY, locked_until)`. A failure inserts a row, then counts the address's rows
newer than an hour; at 20 it inserts the lock. Alternative: one row per address with a counter and the window's start,
like `sign_in_failure`. Rejected: a fixed window lets 19 failures at its end and 19 at the start of the next pass,
which is not what the spec says. Rows per address stay bounded: once 20 accumulate the address is locked, and locked
attempts add none; the clean-up removes rows older than an hour.

**The address lock is checked first in `Authenticate`**, before the username lookup and the hash. A locked attempt is
refused with `ErrBadCredentials`, logged as a failed sign-in with reason "address locked" and no username (it hasn't
been looked up, and may match no account), and not recorded, so it doesn't extend the lock. Skipping the hash leaks
only that the address is locked, which says nothing about accounts.

**Every other refused password sign-in counts**: unknown username, wrong password, username locked, disabled account.
The failure row goes into the same transaction as the `sign_in_failure` update where there is one; the unknown-user
path opens its own. Refusals by the password-check limit never reach `Authenticate`'s counting and stay uncounted.

**A successful sign-in does not clear the address's failures.** Otherwise anyone holding one account could reset the
count between guesses at others. With a threshold of 20 an hour, a household's typos don't come close.

**Constants beside the existing ones**: `maxAddressFailures = 20`, `addressLockDuration = time.Hour`, both used for
the counting window and the lock length.

**Address key shared with the command line.** `addressKey` moves to `internal/user` as exported `AddressKey`, and
`internal/web` calls it. `user unlock-address` accepts an address or the prefix form the log prints
(`2001:db8::/64`), parses it with `netip`, unmaps it and applies `AddressKey`; anything else fails with "not a valid
address". `Store.UnlockAddress(ctx, key)` deletes the address's lock and failure rows in one transaction, and succeeds
also when the address was not locked, printing "Unlocked <key>." either way.

**Clean-up**: `DeleteStaleFailures` also deletes address failures older than an hour and expired address locks.

**Log**: "sign-in address lock started" at Warn, with `address`, next to the existing "sign-in lock started".

## Risks / Trade-offs

- [Several people behind one address (a shared NAT, a reverse proxy not listed as trusted) share the count] → 20 an
  hour is wide for a household; passkeys and sign-in links still work, and `user unlock-address` lifts it. The README
  points at trusted proxies.
- [An attacker can lock out the household's own address by sending 20 bad attempts from it] → only possible from
  inside that address; same mitigations as above.
- [IPv6 attackers with more than one /64 get 20 an hour per /64] → the request limit and the username lock still
  apply; out of scope.

## Migration Plan

New goose migration `00014_sign_in_address_lock.sql` creating both tables (down drops them). No existing data
changes; rollback by deploying the previous image after running the down migration, or leaving the unused tables.

# Proposal

## Why

The current sign-in lock counts failures per username and address, so one address can try 2 wrong passwords on every
username, then wait 15 minutes and repeat, without ever being locked. Failures with usernames that match no account
count for nothing at all. A second limit per address alone, whatever usernames are tried, stops that kind of
guessing while staying wide enough that a household's typos never reach it.

## What Changes

- After 20 failed password sign-ins from one address within an hour, whatever usernames were tried (including ones
  that match no account), password sign-ins from that address are refused for an hour, for every username, with the
  same message as wrong credentials. The address is the same key as today: an IPv4 address, or the /64 of an IPv6
  address.
- Passkey sign-in and sign-in links keep working from a locked address, as they do for a locked username.
- The address lock survives a restart.
- A new command, `user unlock-address ADDRESS`, lifts an address lock and forgets that address's failures.
- A log line when an address lock starts, with the address.
- The existing username + address lock (3 failures, 15 minutes, `user unlock`) is unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `user-accounts`: a new requirement for the address lock; the command-line requirement gains `user unlock-address`;
  the security log requirement gains the address lock starting.

## Impact

- `internal/user`: a table of failures per address (new migration), checked and updated in `Authenticate`, cleaned
  up with the other stale failures; a method to lift an address lock.
- `internal/web/address.go`: the address-key function becomes usable by the command line, to normalise the address
  given to `user unlock-address`.
- `cmd/hausbuch/user.go`: the new command and its usage line.
- README: the address lock and the new command.

## Out of scope

- Changing the existing username + address lock, the request limit or the password-check limit.
- Making the thresholds configurable.
- Locking passkey sign-in or sign-in links by address.
- Listing locked addresses from the command line: the log names them.
- Any web interface for locks.

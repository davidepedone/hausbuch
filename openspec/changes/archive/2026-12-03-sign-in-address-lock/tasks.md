# Tasks

## 1. Accounts

- [x] 1.1 Add migration `00014_sign_in_address_lock.sql` (`sign_in_address_failure`, `sign_in_address_lock`) and
  verify its Down with a throwaway test
- [x] 1.2 Move `addressKey` to `internal/user` as `AddressKey`, used by `internal/web`; verify the existing address
  and "Same IPv6 block" tests stay green
- [x] 1.3 Check, count and start the address lock in `Authenticate`; verify tests for "Lock after failures with many
  usernames", "Below the threshold", "Failures spread over more than an hour", "Other address unaffected", "Address
  lock expires", "Refused attempts don't extend the lock" and "Address lock survives a restart", and that a locked
  attempt does not check the password
- [x] 1.4 Add `UnlockAddress` and extend `DeleteStaleFailures` to address failures and locks; verify a test lifting a
  lock and forgetting the failures, and the clean-up test covering old failures and expired locks while a running lock
  stays

## 2. Command line and log

- [x] 2.1 Add `user unlock-address ADDRESS` and its usage line; verify `user_test.go` tests for "Unlock an address"
  (IPv4, an IPv6 address in the locked /64, and the `/64` form the log prints) and "Unlock an invalid address"
- [x] 2.2 Log "sign-in address lock started"; verify an `events_test.go` test for "Address lock starts" with the
  address and without the username typed
- [x] 2.3 Describe the address lock and `user unlock-address` in the README's Accounts section; verify the commands
  shown run as written with the built binary

## 3. Integration

- [x] 3.1 Verify the web tests for "Same IPv6 block" and "Passkey and link still work" against a locked address, and
  `make check` green
- [x] 3.2 In a browser, fail 20 sign-ins with made-up usernames, check the right password is refused with the usual
  message, run `user unlock-address`, and sign in

## Workflow follow-up

- Archive the change after the PR is merged (`/opsx:archive`).

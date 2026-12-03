# Spec Delta

## ADDED Requirements

### Requirement: Repeated failed sign-ins lock the address
After 20 failed password sign-ins from one address within an hour, whatever usernames were tried, including ones that
match no account, the system SHALL refuse password sign-ins from that address for an hour, for every username, even
with the right password, with the same message as for wrong credentials. Attempts refused by this lock SHALL NOT
extend it. Other addresses SHALL NOT be affected. The lock SHALL survive a restart.

#### Scenario: Lock after failures with many usernames
- **WHEN** 20 password sign-ins fail from one address within an hour, each for a different username, some matching no
  account, and the right password for an account is then submitted from that address within the hour
- **THEN** the user is not signed in, and the message is the same as for wrong credentials

#### Scenario: Below the threshold
- **WHEN** 19 password sign-ins fail from one address within an hour, never 3 in a row for the same username, and the
  right password for an account is then submitted from that address
- **THEN** the user is signed in

#### Scenario: Failures spread over more than an hour
- **WHEN** 20 password sign-ins fail from one address, more than an hour passing between the first and the last
- **THEN** the right password for an account then signs its user in from that address

#### Scenario: Other address unaffected
- **WHEN** an address is locked and the right password is submitted from another address
- **THEN** the user is signed in

#### Scenario: Same IPv6 block
- **WHEN** two IPv6 addresses sharing their first 64 bits make 20 failed password sign-ins within an hour between
  them, and the right password is then submitted from one of them
- **THEN** the user is not signed in

#### Scenario: Address lock expires
- **WHEN** an hour has passed since the failure that locked an address
- **THEN** the right password signs the user in from that address

#### Scenario: Refused attempts don't extend the lock
- **WHEN** an address is locked, more password sign-ins are submitted from it during the hour, and the hour since the
  failure that locked it then passes
- **THEN** the right password signs the user in from that address

#### Scenario: Passkey and link still work
- **WHEN** an address is locked and a user signs in from it with a passkey or with a valid sign-in link
- **THEN** the user is signed in

#### Scenario: Address lock survives a restart
- **WHEN** an address is locked and the server restarts within the hour
- **THEN** the right password from that address still does not sign the user in

## MODIFIED Requirements

### Requirement: Accounts managed from the command line
The application binary SHALL provide `user` commands to add an account (username and display name), list accounts
with their state, set an account's password, disable and enable an account, lift a username's locks, lift an
address's lock, and print a one-time sign-in link for an account. They SHALL work while the server is running. There
SHALL be no self-registration and no account management in the web interface beyond a user's own password and
passkeys.

#### Scenario: Add an account
- **WHEN** `user add` is run with an unused username and a display name, and a password is entered
- **THEN** the new user can sign in with that password

#### Scenario: Duplicate username
- **WHEN** `user add` is run with a username that matches an existing one ignoring case
- **THEN** the command fails, says the username is taken, and creates nothing

#### Scenario: List accounts
- **WHEN** `user list` is run
- **THEN** it shows every account's username, display name, whether it is disabled and whether it is locked

#### Scenario: Set a password
- **WHEN** `user set-password` is run for an account and a new password is entered
- **THEN** the new password works for the next sign-in and the old one does not

#### Scenario: Disable an account
- **WHEN** `user disable` is run for an account
- **THEN** that user's existing sessions end and they can no longer sign in, and their past edits still show their
  name

#### Scenario: Enable an account
- **WHEN** `user enable` is run for a disabled account
- **THEN** that user can sign in again

#### Scenario: Print a sign-in link
- **WHEN** `user link` is run for an enabled account
- **THEN** it prints a one-time sign-in link for that account

#### Scenario: Unlock an address
- **WHEN** an address is locked and `user unlock-address` is run with it, or with any IPv6 address in the same first
  64 bits
- **THEN** the right password signs a user in from that address immediately, and its earlier failures no longer count

#### Scenario: Unlock an invalid address
- **WHEN** `user unlock-address` is run with something that is not an IP address
- **THEN** the command fails and says the address is not valid

### Requirement: Security events logged
The system SHALL write a line to its log for each sign-in and failed sign-in, with the method (password, passkey or
link) and the address; a lock of a username or of an address starting; a request refused by the request limit or the
password-check limit; a sign-in link opened when not valid; a passkey added or removed; and a password changed. A line
SHALL name the account when one is concerned, and SHALL NOT contain passwords, link tokens, or usernames typed that
match no account.

#### Scenario: Failed sign-in
- **WHEN** a sign-in with a wrong password fails for an existing username
- **THEN** the log has a line saying a password sign-in failed, with the username and the address, and without the
  password

#### Scenario: Unknown username
- **WHEN** a sign-in fails for a username that matches no account
- **THEN** the log has a line saying a password sign-in failed for an unknown username, with the address, and without
  what was typed

#### Scenario: Link used
- **WHEN** a user signs in with a sign-in link
- **THEN** the log has a line saying they signed in with a link, with the address, and without the link's token

#### Scenario: Address lock starts
- **WHEN** a failed password sign-in locks an address
- **THEN** the log has a line saying an address lock started, with the address, and without the username typed

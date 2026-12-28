# Spec Delta

## MODIFIED Requirements

### Requirement: Accounts managed from the command line
The application binary SHALL provide `user` commands to add an account (username and display name), list accounts with
their state, set an account's password, disable and enable an account, lift a username's locks, lift an address's
lock, and print a one-time sign-in link for an account. They SHALL work while the server is running. When the
installation has exactly one household, `user add` SHALL make the new account a member of it. There SHALL be no
self-registration and no account management in the web interface beyond a user's own password and passkeys.

#### Scenario: Add an account
- **WHEN** `user add` is run with an unused username and a display name, and a password is entered
- **THEN** the new user can sign in with that password

#### Scenario: Add an account with one household
- **WHEN** the installation has exactly one household and `user add` creates an account
- **THEN** the new account is a member of that household, and the command says so

#### Scenario: Add an account with several households
- **WHEN** the installation has more than one household and `user add` creates an account
- **THEN** the new account is a member of none, and the command says to add it to a household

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

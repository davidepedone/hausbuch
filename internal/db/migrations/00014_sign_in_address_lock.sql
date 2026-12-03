-- +goose Up
-- Failed password sign-ins per address (an IPv4 address or an IPv6 /64), whatever username was tried, one row each, so
-- that the failures of the last hour can be counted exactly.
CREATE TABLE sign_in_address_failure (
    address   TEXT    NOT NULL,
    -- Unix seconds.
    failed_at INTEGER NOT NULL
);
CREATE INDEX sign_in_address_failure_address ON sign_in_address_failure (address, failed_at);

-- Addresses refused password sign-ins until locked_until (Unix seconds).
CREATE TABLE sign_in_address_lock (
    address      TEXT    PRIMARY KEY,
    locked_until INTEGER NOT NULL
);

-- +goose Down
DROP TABLE sign_in_address_lock;
DROP TABLE sign_in_address_failure;

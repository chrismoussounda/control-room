CREATE TABLE machines (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    token_hash BLOB NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    last_seen_at INTEGER
) STRICT;

CREATE TABLE codes (
    hash BLOB PRIMARY KEY,
    purpose TEXT NOT NULL,
    expires_at INTEGER NOT NULL
) STRICT;

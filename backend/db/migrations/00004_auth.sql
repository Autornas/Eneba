-- Accounts and server-side sessions.

-- +goose Up
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         text NOT NULL CHECK (length(email) BETWEEN 3 AND 254 AND email ~ '^[^@\s]+@[^@\s]+$'),
    password_hash text NOT NULL, -- bcrypt: includes its own salt and cost
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Case-insensitive uniqueness: "Ann@Mail.com" and "ann@mail.com" are the same account.
-- The email is stored as typed (for display); lookups use lower(email), which this index serves.
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

-- One row per signed-in browser. The cookie holds a random 32-byte token; the database holds
-- only its SHA-256 hash. If this table ever leaks (backup, SQL injection, a stolen dump), the
-- hashes can't be turned back into cookies, so nobody can sign in as the users. The token is
-- random and 256 bits long, so a plain fast hash is enough here (no salt/bcrypt needed: there
-- is no dictionary of likely tokens to guess from, unlike passwords).
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
-- "DELETE FROM sessions WHERE expires_at <= now()" runs on every login.
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

-- +goose Down
DROP TABLE sessions;
DROP TABLE users;

-- +goose Up
-- +goose StatementBegin

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Go checks the registration secret from configuration and validates passwords
-- before hashing them. Store an encoded, salted password hash in users.
-- Issue independent random bearer tokens. Store only their SHA-256 digests.
CREATE TABLE sessions (
    token_digest bytea PRIMARY KEY CHECK (octet_length(token_digest) = 32),
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL
);

CREATE TABLE documents (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    name         text NOT NULL,
    is_public    boolean NOT NULL DEFAULT false,
    is_file      boolean NOT NULL DEFAULT false,
    mime         text,
    json_body    jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT documents_is_json CHECK (is_file IS FALSE AND mime IS NULL AND json_body IS NOT NULL),
    CONSTRAINT documents_is_file CHECK (is_file IS TRUE AND mime IS NOT NULL AND json_body IS NULL)
);

-- Resolve one user's ordered page. UUID breaks ties even within one upload batch.
CREATE INDEX documents_user_list_idx ON documents (user_id, name, created_at, id);

-- A row grants read access only. Ownership and public access need no rows here.
CREATE TABLE document_grants (
    document_id uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    user_id     bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (document_id, user_id)
);

CREATE INDEX document_grants_user_idx ON document_grants (user_id, document_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS document_grants_user_idx;
DROP INDEX IF EXISTS documents_user_list_idx;

DROP TABLE IF EXISTS document_grants;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;

-- +goose StatementEnd
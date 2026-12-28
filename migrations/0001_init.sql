-- +goose Up

CREATE TYPE document_status AS ENUM ('UPLOADING', 'DELETING' 'OK', 'FAILED');

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_digest bytea PRIMARY KEY CHECK (octet_length(token_digest) = 32), -- SHA-256 digests
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at   timestamptz NOT NULL
);

CREATE TABLE documents (
    id           uuid PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    name         text NOT NULL,
    is_public    boolean NOT NULL DEFAULT false,
    is_file      boolean NOT NULL DEFAULT false,
    size         bigint NOT NULL,
    mime         text NOT NULL, -- content-type
    etag         text NOT NULL DEFAULT '1.0',
    json_body    jsonb,
    status       document_status NOT NULL DEFAULT 'UPLOADING',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT documents_is_json CHECK (is_file IS FALSE AND mime IS NULL AND json_body IS NOT NULL),
    CONSTRAINT documents_is_file CHECK (is_file IS TRUE AND mime IS NOT NULL AND json_body IS NULL)
);

CREATE INDEX documents_user_list_idx ON documents (user_id, name, created_at, id); -- id to sort in case when created_at values are equal.

CREATE TABLE document_grants (
    document_id uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    user_id     bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (document_id, user_id)
);

CREATE INDEX document_grants_user_idx ON document_grants (user_id, document_id);

-- +goose Down

DROP INDEX IF EXISTS document_grants_user_idx;
DROP INDEX IF EXISTS documents_user_list_idx;

DROP TABLE IF EXISTS document_grants;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
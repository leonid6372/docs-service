-- +goose Up
-- +goose StatementBegin

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    login         text COLLATE "C" NOT NULL UNIQUE
                  CHECK (login ~ '^[A-Za-z0-9]{8,}$'),
    password_hash text NOT NULL CHECK (password_hash <> '')
);

-- Go checks the registration secret from configuration and validates passwords
-- before hashing them. Store an encoded, salted password hash in users.
-- Issue independent random bearer tokens. Store only their SHA-256 digests.
CREATE TABLE sessions (
    token_digest bytea PRIMARY KEY CHECK (octet_length(token_digest) = 32),
    user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL CHECK (expires_at > created_at)
);

CREATE INDEX sessions_expiry_idx ON sessions (expires_at);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE documents (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id     bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    name         text NOT NULL CHECK (btrim(name) <> ''),
    mime         text NOT NULL CHECK (btrim(mime) <> ''),
    is_public    boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    json_body    json,
    file_bytes   bytea,
    is_file      boolean GENERATED ALWAYS AS (file_bytes IS NOT NULL) STORED,
    -- A file may include JSON. SQL NULL means the part was absent.
    CONSTRAINT documents_have_content CHECK (file_bytes IS NOT NULL OR json_body IS NOT NULL)
);

-- Resolve one owner's ordered page. UUID breaks ties even within one upload batch.
CREATE INDEX documents_owner_list_idx ON documents (owner_id, name, created_at, id);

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

-- +goose StatementEnd
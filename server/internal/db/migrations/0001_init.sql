CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE users (
    id            bigserial PRIMARY KEY,
    username      text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    is_admin      boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

-- One row per file or folder under the library root. Paths are relative and
-- slash-separated; the root itself is not stored.
CREATE TABLE files (
    id         bigserial PRIMARY KEY,
    path       text NOT NULL UNIQUE,
    parent     text NOT NULL,
    name       text NOT NULL,
    is_dir     boolean NOT NULL,
    size       bigint NOT NULL DEFAULT 0,
    mtime      timestamptz NOT NULL,
    kind       text NOT NULL,
    mime       text NOT NULL DEFAULT '',
    scan_gen   bigint NOT NULL,                 -- scan that last saw this file
    thumb_done boolean NOT NULL DEFAULT false,  -- reset when size or mtime change
    ml_done    boolean NOT NULL DEFAULT false
);
CREATE INDEX files_parent_idx     ON files (parent);
CREATE INDEX files_scan_gen_idx   ON files (scan_gen);
CREATE INDEX files_name_trgm_idx  ON files USING gin (name gin_trgm_ops);
CREATE INDEX files_thumb_todo_idx ON files (id) WHERE NOT thumb_done AND kind IN ('image', 'video');
CREATE INDEX files_ml_todo_idx    ON files (id) WHERE NOT ml_done AND kind IN ('image', 'video');

-- CLIP embeddings (ViT-B/32, 512 dimensions) for smart search.
CREATE TABLE file_embeddings (
    file_id    bigint PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    model      text NOT NULL,
    embedding  vector(512) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX file_embeddings_hnsw_idx ON file_embeddings USING hnsw (embedding vector_cosine_ops);

-- Background work queue, claimed with FOR UPDATE SKIP LOCKED.
CREATE TABLE jobs (
    id         bigserial PRIMARY KEY,
    kind       text NOT NULL,
    file_id    bigint NOT NULL REFERENCES files (id) ON DELETE CASCADE,
    status     text NOT NULL DEFAULT 'pending',
    attempts   int NOT NULL DEFAULT 0,
    run_after  timestamptz NOT NULL DEFAULT now(),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, file_id)
);
CREATE INDEX jobs_pending_idx ON jobs (id) WHERE status = 'pending';

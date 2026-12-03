-- Subtree lookups (path LIKE 'folder/%') can't use the unique index on path
-- unless the database uses the C collation; text_pattern_ops always works.
CREATE INDEX files_path_prefix_idx ON files (path text_pattern_ops);

-- Recently changed files (GET /api/recent).
CREATE INDEX files_recent_idx ON files (mtime DESC) WHERE NOT is_dir;

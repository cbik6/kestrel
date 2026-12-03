-- Documents (PDFs, Office and ODF files) get thumbnails too, so the
-- thumbnail to-do index covers them. Files that turn out to have no
-- thumbnail (plain text, Office files saved without a preview) are marked
-- done after one attempt.
DROP INDEX IF EXISTS files_thumb_todo_idx;
CREATE INDEX files_thumb_todo_idx ON files (id) WHERE NOT thumb_done AND kind IN ('image', 'video', 'document');

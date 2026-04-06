-- Migration: Create notes table
-- Description: Initial schema for note management with tagging support
-- Author: LifeOS Team

CREATE TABLE IF NOT EXISTS notes (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK(LENGTH(title) > 0 AND LENGTH(title) <= 200),
    content TEXT DEFAULT '',
    is_archived INTEGER DEFAULT 0 CHECK(is_archived IN (0, 1)),
    archived_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_notes_user_id ON notes (user_id);
CREATE INDEX IF NOT EXISTS idx_notes_is_archived ON notes (is_archived);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes (created_at);

-- Create tags table for reusable tags
CREATE TABLE IF NOT EXISTS tags (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL CHECK(LENGTH(name) > 0 AND LENGTH(name) <= 50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Index for tag lookups
CREATE INDEX IF NOT EXISTS idx_tags_name_lower ON tags (LOWER(name));

-- Create note_tags junction table for many-to-many relationship
CREATE TABLE IF NOT EXISTS note_tags (
    note_id TEXT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    tag_name TEXT NOT NULL REFERENCES tags(name) ON DELETE CASCADE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (note_id, tag_name)
);

CREATE INDEX IF NOT EXISTS idx_note_tags_tag_name ON note_tags (LOWER(tag_name));

-- Trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_notes_updated_at
AFTER UPDATE ON notes
BEGIN
    UPDATE notes SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;

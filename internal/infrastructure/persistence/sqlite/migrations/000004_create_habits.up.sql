-- Migration: Create habits table
-- Description: Initial schema for habit tracking with streak counter and progress
-- Author: LifeOS Team
-- Date: 2024-01-15

CREATE TABLE IF NOT EXISTS habits (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK(LENGTH(title) > 0 AND LENGTH(title) <= 100),
    description TEXT DEFAULT '',
    current_streak INTEGER DEFAULT 0,
    max_streak INTEGER DEFAULT 0,
    last_check_in DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_habits_user_id ON habits (user_id);

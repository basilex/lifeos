-- Migration: Create users table
-- Description: Initial schema for user management and onboarding tracking
-- Author: LifeOS Team

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    telegram_id INTEGER UNIQUE NOT NULL,
    name TEXT DEFAULT '',
    language TEXT DEFAULT 'en' CHECK(LENGTH(language) >= 2),
    timezone TEXT DEFAULT 'UTC',
    onboarding_status INTEGER DEFAULT 0 CHECK(onboarding_status BETWEEN 0 AND 3),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_users_telegram_id ON users (telegram_id);

-- Trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_users_updated_at
AFTER UPDATE ON users
BEGIN
    UPDATE users SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;

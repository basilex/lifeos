-- Migration: Create tasks table
-- Description: Initial schema for task management with priorities, deadlines and tagging
-- Author: LifeOS Team

CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK(LENGTH(title) > 0 AND LENGTH(title) <= 200),
    description TEXT DEFAULT '',
    priority TEXT DEFAULT 'medium',
    status TEXT DEFAULT 'backlog',
    deadline DATETIME,
    is_recurring INTEGER DEFAULT 0 CHECK(is_recurring IN (0, 1)),
    recurrence TEXT DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_tasks_user_id ON tasks (user_id);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_deadline ON tasks (deadline);
CREATE INDEX IF NOT EXISTS idx_tasks_is_recurring ON tasks (is_recurring);

-- Create task_tags junction table for tagging tasks
CREATE TABLE IF NOT EXISTS task_tags (
    task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    tag_name TEXT NOT NULL CHECK(LENGTH(tag_name) > 0 AND LENGTH(tag_name) <= 50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (task_id, tag_name)
);

CREATE INDEX IF NOT EXISTS idx_task_tags_tag_name ON task_tags (LOWER(tag_name));

-- Trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_tasks_updated_at
AFTER UPDATE ON tasks
BEGIN
    UPDATE tasks SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;

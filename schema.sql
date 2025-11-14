-- GoTasker Database Schema
-- SQLite Database Schema for Task Management

-- Drop existing tables if they exist (for clean setup)
DROP TABLE IF EXISTS tasks;

-- Create tasks table
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    due_time DATETIME NOT NULL,
    status TEXT NOT NULL CHECK(status IN ('pending', 'completed')),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

-- Create indexes for better query performance
CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_time ON tasks(due_time);
CREATE INDEX idx_tasks_created_at ON tasks(created_at);

-- Sample data (optional)
-- Uncomment to insert sample tasks

-- INSERT INTO tasks (id, title, description, due_time, status, created_at, updated_at) VALUES
-- ('550e8400-e29b-41d4-a716-446655440001', 
--  'Complete project documentation', 
--  'Write comprehensive README and API docs', 
--  datetime('now', '+2 days'), 
--  'pending', 
--  datetime('now'), 
--  datetime('now'));

-- INSERT INTO tasks (id, title, description, due_time, status, created_at, updated_at) VALUES
-- ('550e8400-e29b-41d4-a716-446655440002', 
--  'Review pull requests', 
--  'Review and merge pending PRs', 
--  datetime('now', '+1 day'), 
--  'pending', 
--  datetime('now'), 
--  datetime('now'));

-- INSERT INTO tasks (id, title, description, due_time, status, created_at, updated_at) VALUES
-- ('550e8400-e29b-41d4-a716-446655440003', 
--  'Setup CI/CD pipeline', 
--  'Configure GitHub Actions for automated testing', 
--  datetime('now', '+3 days'), 
--  'pending', 
--  datetime('now'), 
--  datetime('now'));

-- Useful queries for testing

-- Get all pending tasks
-- SELECT * FROM tasks WHERE status = 'pending' ORDER BY due_time ASC;

-- Get all completed tasks
-- SELECT * FROM tasks WHERE status = 'completed' ORDER BY updated_at DESC;

-- Get overdue tasks
-- SELECT * FROM tasks WHERE status = 'pending' AND due_time < datetime('now');

-- Get tasks due in the next 24 hours
-- SELECT * FROM tasks WHERE status = 'pending' AND due_time BETWEEN datetime('now') AND datetime('now', '+1 day');

-- Count tasks by status
-- SELECT status, COUNT(*) as count FROM tasks GROUP BY status;


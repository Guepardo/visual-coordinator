CREATE TABLE IF NOT EXISTS events (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    payload TEXT NOT NULL CHECK (json_valid(payload)),
    created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS task_logs (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    level TEXT NOT NULL,
    message TEXT NOT NULL,
    agent_id TEXT NOT NULL DEFAULT '',
    metadata TEXT NOT NULL CHECK (json_valid(metadata)),
    created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS events_plan_created_idx ON events(plan_id, created_at, id);
CREATE INDEX IF NOT EXISTS events_task_created_idx ON events(task_id, created_at, id);
CREATE INDEX IF NOT EXISTS task_logs_task_created_idx ON task_logs(task_id, created_at, id);

CREATE TABLE plan_documents (
    plan_id TEXT PRIMARY KEY NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    revision INTEGER NOT NULL CHECK (revision >= 1),
    submitted_revision INTEGER NULL,
    submitted_at DATETIME NULL,
    approved_revision INTEGER NULL,
    approved_at DATETIME NULL,
    updated_by TEXT NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE plan_sections (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    level INTEGER NOT NULL CHECK (level BETWEEN 0 AND 6),
    heading TEXT NOT NULL DEFAULT '',
    body_markdown TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    UNIQUE (plan_id, position)
);

CREATE INDEX plan_sections_plan_position_idx ON plan_sections(plan_id, position);

CREATE TABLE plan_feedback (
    id TEXT PRIMARY KEY,
    plan_id TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    batch_id TEXT NOT NULL,
    revision INTEGER NOT NULL,
    section_id TEXT NULL REFERENCES plan_sections(id) ON DELETE SET NULL,
    section_heading TEXT NOT NULL DEFAULT '',
    excerpt TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('open', 'addressed')),
    resolution_note TEXT NOT NULL DEFAULT '',
    addressed_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    addressed_at DATETIME NULL
);

CREATE INDEX plan_feedback_plan_status_created_idx ON plan_feedback(plan_id, status, created_at);
CREATE INDEX plan_feedback_batch_idx ON plan_feedback(batch_id);

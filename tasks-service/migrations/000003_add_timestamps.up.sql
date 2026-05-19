ALTER TABLE tasks.tasks ADD COLUMN created_at TIMESTAMPTZ NOT NULL;

ALTER TABLE tasks.tasks ADD CONSTRAINT tasks_completed_check CHECK (
    (completed = FALSE AND completed_at IS NULL) OR
    (completed = TRUE AND completed_at IS NOT NULL AND completed_at >= created_at)
);
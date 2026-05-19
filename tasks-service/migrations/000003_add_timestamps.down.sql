ALTER TABLE tasks.tasks DROP CONSTRAINT IF EXISTS tasks_completed_check;
ALTER TABLE tasks.tasks DROP COLUMN IF EXISTS created_at;
CREATE INDEX IF NOT EXISTS tasks_status_created_idx
    ON tasks (status, created_at DESC);

CREATE INDEX IF NOT EXISTS tasks_department_created_idx
    ON tasks (department, created_at DESC);

CREATE INDEX IF NOT EXISTS tasks_week_created_idx
    ON tasks (week_key, created_at DESC);

CREATE INDEX IF NOT EXISTS tasks_created_by_idx
    ON tasks (created_by);

CREATE INDEX IF NOT EXISTS tasks_audit_by_idx
    ON tasks (audit_by)
    WHERE audit_by IS NOT NULL;

CREATE INDEX IF NOT EXISTS tasks_scheduled_due_idx
    ON tasks (scheduled_at)
    WHERE status = 'scheduled' AND scheduled_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS task_events_actor_idx
    ON task_events (actor_id)
    WHERE actor_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS task_preferences_task_idx
    ON task_preferences (task_id);

CREATE INDEX IF NOT EXISTS app_settings_updated_by_idx
    ON app_settings (updated_by)
    WHERE updated_by IS NOT NULL;

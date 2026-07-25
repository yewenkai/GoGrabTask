CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    username varchar(64) NOT NULL,
    password_hash text NOT NULL,
    display_name varchar(120) NOT NULL,
    email varchar(255) NOT NULL DEFAULT '',
    department varchar(120) NOT NULL,
    role varchar(24) NOT NULL CHECK (role IN ('super', 'admin', 'reviewer', 'member')),
    must_change_password boolean NOT NULL DEFAULT false,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS users_username_lower_uq ON users (lower(username));
CREATE INDEX IF NOT EXISTS users_department_idx ON users (department);

CREATE TABLE IF NOT EXISTS task_sequences (
    week_key varchar(16) PRIMARY KEY,
    next_value bigint NOT NULL
);

CREATE TABLE IF NOT EXISTS tasks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code varchar(32) NOT NULL UNIQUE,
    title varchar(200) NOT NULL,
    description text NOT NULL DEFAULT '',
    points integer NOT NULL DEFAULT 0 CHECK (points >= 0),
    department varchar(120) NOT NULL,
    status varchar(32) NOT NULL CHECK (status IN (
        'pending_review', 'revision_needed', 'scheduled', 'open', 'claimed',
        'waiting_review', 'submission_fix', 'completed', 'voided'
    )),
    assignee_id uuid REFERENCES users(id) ON DELETE SET NULL,
    feedback text NOT NULL DEFAULT '',
    material_path text NOT NULL DEFAULT '',
    material_name text NOT NULL DEFAULT '',
    audit_comment text NOT NULL DEFAULT '',
    audit_by uuid REFERENCES users(id) ON DELETE SET NULL,
    scheduled_at timestamptz,
    claim_deadline timestamptz,
    week_key varchar(16) NOT NULL,
    created_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS tasks_week_status_idx ON tasks (week_key, status);
CREATE INDEX IF NOT EXISTS tasks_department_idx ON tasks (department);
CREATE INDEX IF NOT EXISTS tasks_assignee_idx ON tasks (assignee_id);
CREATE INDEX IF NOT EXISTS tasks_created_at_idx ON tasks (created_at DESC);

CREATE TABLE IF NOT EXISTS task_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id uuid NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    event_type varchar(64) NOT NULL,
    from_status varchar(32) NOT NULL DEFAULT '',
    to_status varchar(32) NOT NULL DEFAULT '',
    comment text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS task_events_task_created_idx ON task_events (task_id, created_at DESC);

CREATE TABLE IF NOT EXISTS task_preferences (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id uuid NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    week_key varchar(16) NOT NULL,
    rank integer NOT NULL CHECK (rank > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, task_id),
    UNIQUE (user_id, week_key, rank)
);
CREATE INDEX IF NOT EXISTS task_preferences_week_idx ON task_preferences (week_key, rank);

CREATE TABLE IF NOT EXISTS app_settings (
    key varchar(100) PRIMARY KEY,
    value jsonb NOT NULL,
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO app_settings (key, value)
VALUES ('public_access', '{"enabled":false,"password_hash":""}'::jsonb)
ON CONFLICT (key) DO NOTHING;

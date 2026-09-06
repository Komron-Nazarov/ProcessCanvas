DO $$ BEGIN
  CREATE TYPE process_run_status AS ENUM ('active', 'completed', 'cancelled');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS process_runs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  process_id uuid NOT NULL REFERENCES processes(id) ON DELETE CASCADE,
  workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  process_name text NOT NULL,
  process_version integer NOT NULL,
  status process_run_status NOT NULL DEFAULT 'active',
  current_node_id text NOT NULL,
  current_node_label text NOT NULL,
  current_node_type text NOT NULL,
  current_assignee text NOT NULL DEFAULT '',
  nodes jsonb NOT NULL,
  edges jsonb NOT NULL,
  due_at timestamptz,
  started_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  started_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  completed_at timestamptz
);
CREATE INDEX IF NOT EXISTS process_runs_workspace_status_idx ON process_runs(workspace_id, status, updated_at DESC);
CREATE INDEX IF NOT EXISTS process_runs_process_idx ON process_runs(process_id, started_at DESC);
CREATE INDEX IF NOT EXISTS process_runs_due_idx ON process_runs(due_at) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS process_run_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  run_id uuid NOT NULL REFERENCES process_runs(id) ON DELETE CASCADE,
  event_type text NOT NULL CHECK (event_type IN ('started', 'step_completed', 'completed', 'cancelled')),
  node_id text,
  node_label text NOT NULL DEFAULT '',
  branch text CHECK (branch IS NULL OR branch IN ('yes', 'no')),
  note text NOT NULL DEFAULT '',
  actor_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS process_run_events_run_idx ON process_run_events(run_id, created_at ASC);

-- 000004_schedule_log.up.sql — 排程執行記錄（scheduler 寫入）
CREATE TABLE IF NOT EXISTS schedule_log (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    schedule_name TEXT NOT NULL,
    started_at    TIMESTAMPTZ NOT NULL,
    completed_at  TIMESTAMPTZ,
    status        TEXT NOT NULL DEFAULT 'running',
    message       TEXT,
    error_detail  TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_schedule_log_name ON schedule_log (schedule_name);
CREATE INDEX IF NOT EXISTS idx_schedule_log_date ON schedule_log (started_at DESC);

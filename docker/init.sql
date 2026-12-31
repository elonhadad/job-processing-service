CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    priority INTEGER DEFAULT 3,
    lease_expires_at TIMESTAMPTZ,
    claim_token TEXT,
    CONSTRAINT job_status_check
        CHECK (status IN ('pending', 'done', 'processing'))
);
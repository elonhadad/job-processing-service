BEGIN;
ALTER TABLE jobs DROP CONSTRAINT job_status_check;
ALTER TABLE jobs ADD CONSTRAINT job_status_check
    CHECK (status IN ('pending', 'done', 'processing'));
COMMIT;
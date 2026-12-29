BEGIN;
ALTER TABLE jobs
    ADD COLUMN lease_expires_at TIMESTAMPTZ,
    ADD COLUMN claim_token TEXT;
COMMIT;
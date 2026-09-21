DROP INDEX IF EXISTS idx_targets_client;

ALTER TABLE targets
    RENAME COLUMN created_by_user_id TO user_id;

ALTER TABLE targets
    ALTER COLUMN client_id DROP NOT NULL;

ALTER TABLE targets
    DROP COLUMN client_id;

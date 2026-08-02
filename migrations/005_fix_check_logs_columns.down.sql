ALTER TABLE check_logs
    ADD COLUMN IF NOT EXISTS status VARCHAR(20);

UPDATE check_logs
SET status = CASE WHEN is_up THEN 'up' ELSE 'down' END
WHERE status IS NULL;

ALTER TABLE check_logs
    ALTER COLUMN status SET NOT NULL;

ALTER TABLE check_logs
    DROP COLUMN is_up;

ALTER TABLE check_logs
    RENAME COLUMN response_time_ms TO response_time;
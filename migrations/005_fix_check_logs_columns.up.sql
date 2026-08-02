-- Приводим check_logs к схеме
ALTER TABLE check_logs
    RENAME COLUMN response_time TO response_time_ms;

ALTER TABLE check_logs
    ADD COLUMN IF NOT EXISTS is_up BOOLEAN;

-- Бэкафилл is_up на основе старого текстового статуса, если в таблице
-- уже есть данные (у нас там, вероятно, всего пара мусорных тестовых строк).
UPDATE check_logs
SET is_up = (status = 'up')
WHERE is_up IS NULL;

ALTER TABLE check_logs
    ALTER COLUMN is_up SET NOT NULL;

ALTER TABLE check_logs
    DROP COLUMN status;
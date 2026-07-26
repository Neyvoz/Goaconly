-- Откат: возвращаем company_name/plan_id на users, убираем agency_id/role.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS company_name VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS plan_id INTEGER NOT NULL REFERENCES plans(id) DEFAULT 1;

ALTER TABLE users
    DROP COLUMN IF EXISTS agency_id,
    DROP COLUMN IF EXISTS role;

DROP INDEX IF EXISTS idx_clients_agency;
DROP TABLE IF EXISTS clients;
DROP TABLE IF EXISTS agencies;
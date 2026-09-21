-- Agencies: платящий тенант системы.
CREATE TABLE IF NOT EXISTS agencies (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    plan_id    INTEGER NOT NULL REFERENCES plans(id) DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Clients: конечный заказчик агентства (пока не используется в repository-слое,
-- Target ещё владеет через user_id — задел на будущий шаг).
CREATE TABLE IF NOT EXISTS clients (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agency_id  UUID NOT NULL REFERENCES agencies(id) ON DELETE CASCADE,
    name       VARCHAR(255) NOT NULL,
    slug       VARCHAR(100) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_clients_agency ON clients (agency_id);

-- Users: миграция владения с company_name/plan_id на agency_id/role.
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS agency_id UUID REFERENCES agencies(id),
    ADD COLUMN IF NOT EXISTS role VARCHAR(20) NOT NULL DEFAULT 'owner'
        CHECK (role IN ('owner', 'admin', 'viewer'));

ALTER TABLE users
    DROP COLUMN IF EXISTS company_name,
    DROP COLUMN IF EXISTS plan_id;

ALTER TABLE users
    ALTER COLUMN agency_id SET NOT NULL;

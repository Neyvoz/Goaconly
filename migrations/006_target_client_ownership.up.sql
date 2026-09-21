-- Добавляем колонку nullable — иначе бэкафилл невозможен
ALTER TABLE targets
    ADD COLUMN client_id UUID REFERENCES clients(id) ON DELETE RESTRICT;

-- Для каждого агентства, у которого ещё нет ни одного клиента,
-- создаём Default Client — это чисто миграционный костыль для существующих
-- данных.
INSERT INTO clients (agency_id, name, slug)
SELECT a.id, 'Default Client', 'default-' || a.id
FROM agencies a
WHERE NOT EXISTS (
    SELECT 1 FROM clients c WHERE c.agency_id = a.id
);

-- Проставляем client_id всем существующим targets — через
-- владельца (user_id) находим его agency_id, а через agency_id —
-- Default Client этого агентства.
UPDATE targets t
SET client_id = c.id
FROM users u
JOIN clients c ON c.agency_id = u.agency_id
WHERE t.user_id = u.id
  AND t.client_id IS NULL
  AND c.name = 'Default Client';

-- NULL, миграция должна упасть здесь, а не молча создать битые данные.
ALTER TABLE targets
    ALTER COLUMN client_id SET NOT NULL;

-- аудиторское поле "кто добавил", не владение.
ALTER TABLE targets
    RENAME COLUMN user_id TO created_by_user_id;

CREATE INDEX idx_targets_client ON targets (client_id);

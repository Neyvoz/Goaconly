package postgres

import (
	"context"
	"database/sql"
	"errors"

	"goaconly/internal/domain"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type clientRepo struct {
	db *sql.DB
}

func NewClientRepo(db *sql.DB) *clientRepo {
	return &clientRepo{db: db}
}

// Create вставляет клиента.
func (r *clientRepo) Create(ctx context.Context, c domain.Client) (domain.Client, error) {
	const q = `
		INSERT INTO clients (agency_id, name, slug)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, q, c.AgencyID, c.Name, c.Slug).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.Client{}, domain.ErrDuplicateSlug
		}
		return domain.Client{}, err
	}
	return c, nil
}

// List возвращает всех клиентов агентства.
func (r *clientRepo) List(ctx context.Context, agencyID uuid.UUID) ([]domain.Client, error) {
	const q = `
		SELECT id, agency_id, name, slug, created_at
		FROM clients
		WHERE agency_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q, agencyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []domain.Client
	for rows.Next() {
		var c domain.Client
		if err := rows.Scan(&c.ID, &c.AgencyID, &c.Name, &c.Slug, &c.CreatedAt); err != nil {
			return nil, err
		}
		clients = append(clients, c)
	}
	return clients, rows.Err()
}

// Delete — фильтр по agency_id в WHERE то же что и в targets
func (r *clientRepo) Delete(ctx context.Context, id uuid.UUID, agencyID uuid.UUID) error {
	const q = `DELETE FROM clients WHERE id = $1 AND agency_id = $2`
	result, err := r.db.ExecContext(ctx, q, id, agencyID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrClientNotFound
	}
	return nil
}

package postgres

import (
	"context"
	"database/sql"
	"errors"

	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type agencyRepo struct {
	db *sql.DB
}

func NewAgencyRepo(db *sql.DB) *agencyRepo {
	return &agencyRepo{db: db}
}

func (r *agencyRepo) Create(ctx context.Context, a domain.Agency) (domain.Agency, error) {
	const q = `
		INSERT INTO agencies (name, plan_id)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, q, a.Name, a.PlanID).Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return domain.Agency{}, err
	}
	return a, nil
}

func (r *agencyRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Agency, error) {
	const q = `SELECT id, name, plan_id, created_at FROM agencies WHERE id = $1`
	var a domain.Agency
	err := r.db.QueryRowContext(ctx, q, id).Scan(&a.ID, &a.Name, &a.PlanID, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Agency{}, domain.ErrAgencyNotFound
	}
	if err != nil {
		return domain.Agency{}, err
	}
	return a, nil
}

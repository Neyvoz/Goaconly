package postgres

import (
	"context"
	"database/sql"
	"errors"

	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type targetRepo struct {
	db *sql.DB
}

func NewTargetRepo(db *sql.DB) *targetRepo {
	return &targetRepo{db: db}
}

func (r *targetRepo) GetAllActive(ctx context.Context) ([]domain.Target, error) {
	const q = `
		SELECT id, client_id, url, created_by_user_id, check_interval, keyword_to_find, is_active, created_at, updated_at
		FROM targets
		WHERE is_active = true
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []domain.Target
	for rows.Next() {
		var t domain.Target
		if err := rows.Scan(
			&t.ID, &t.ClientID, &t.URL, &t.CreatedByUserID, &t.CheckInterval,
			&t.KeywordToFind, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func (r *targetRepo) Create(ctx context.Context, agencyID uuid.UUID, t domain.Target) (domain.Target, error) {
	const q = `
		INSERT INTO targets (client_id, created_by_user_id, url, check_interval, keyword_to_find, is_active)
		SELECT c.id, $2, $3, $4, $5, $6
		FROM clients c
		WHERE c.id = $1 AND c.agency_id = $7
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, q,
		t.ClientID, t.CreatedByUserID, t.URL, t.CheckInterval, t.KeywordToFind, t.IsActive, agencyID,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Target{}, domain.ErrClientNotFound
	}
	if err != nil {
		return domain.Target{}, err
	}
	return t, nil
}

func (r *targetRepo) GetByID(ctx context.Context, targetID int64, agencyID uuid.UUID) (domain.Target, error) {
	const q = `
		SELECT t.id, t.client_id, t.created_by_user_id, t.url, t.check_interval,
		       t.keyword_to_find, t.is_active, t.created_at, t.updated_at
		FROM targets t
		JOIN clients c ON c.id = t.client_id
		WHERE t.id = $1 AND c.agency_id = $2
	`
	var t domain.Target
	err := r.db.QueryRowContext(ctx, q, targetID, agencyID).Scan(
		&t.ID, &t.ClientID, &t.CreatedByUserID, &t.URL, &t.CheckInterval,
		&t.KeywordToFind, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Target{}, domain.ErrTargetNotFound
	}
	if err != nil {
		return domain.Target{}, err
	}
	return t, nil
}

func (r *targetRepo) List(ctx context.Context, agencyID uuid.UUID, clientID *uuid.UUID, limit, offset int) ([]domain.Target, int, error) {
	const countQ = `
			SELECT COUNT(*)
			FROM targets t
			JOIN clients c ON c.id = t.client_id
			WHERE c.agency_id = $1 AND ($2::uuid IS NULL OR t.client_id = $2)
		`
	var total int
	if err := r.db.QueryRowContext(ctx, countQ, agencyID, clientID).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listQ = `
	SELECT t.id, t.client_id, t.created_by_user_id, t.url, t.check_interval,
	       t.keyword_to_find, t.is_active, t.created_at, t.updated_at
	FROM targets t
	JOIN clients c ON c.id = t.client_id
	WHERE c.agency_id = $1 AND ($2::uuid IS NULL OR t.client_id = $2)
	ORDER BY t.created_at DESC
	LIMIT $3 OFFSET $4
`
	rows, err := r.db.QueryContext(ctx, listQ, agencyID, clientID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var targets []domain.Target
	for rows.Next() {
		var t domain.Target
		if err := rows.Scan(
			&t.ID, &t.ClientID, &t.CreatedByUserID, &t.URL, &t.CheckInterval,
			&t.KeywordToFind, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		targets = append(targets, t)
	}
	return targets, total, rows.Err()
}

func (r *targetRepo) Update(ctx context.Context, t domain.Target, agencyID uuid.UUID) (domain.Target, error) {
	const q = `
		UPDATE targets t
		SET url = $1, check_interval = $2, keyword_to_find = $3, updated_at = now()
		FROM clients c
		WHERE t.id = $4
		  AND t.client_id = c.id
		  AND c.agency_id = $5
		RETURNING t.updated_at
	`
	err := r.db.QueryRowContext(ctx, q,
		t.URL, t.CheckInterval, t.KeywordToFind, t.ID, agencyID,
	).Scan(&t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Target{}, domain.ErrTargetNotFound
	}
	if err != nil {
		return domain.Target{}, err
	}
	return t, nil
}

func (r *targetRepo) Delete(ctx context.Context, targetID int64, agencyID uuid.UUID) error {
	const q = `
		DELETE FROM targets t
		USING clients c
		WHERE t.id = $1
		  AND t.client_id = c.id
		  AND c.agency_id = $2
	`
	result, err := r.db.ExecContext(ctx, q, targetID, agencyID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrTargetNotFound
	}
	return nil
}

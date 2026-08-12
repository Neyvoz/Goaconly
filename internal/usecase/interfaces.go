package usecase

import (
	"context"
	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type TargetRepository interface {
	Create(ctx context.Context, target domain.Target) (domain.Target, error)
	GetByID(ctx context.Context, id int64, userID uuid.UUID) (domain.Target, error)
	GetAllActive(ctx context.Context) ([]domain.Target, error)
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Target, int, error)
	Update(ctx context.Context, target domain.Target, userID uuid.UUID) (domain.Target, error)
	Delete(ctx context.Context, id int64, userID uuid.UUID) error
}

type CheckResultRepository interface {
	Save(ctx context.Context, result domain.CheckResult) error
	GetLatestByTargetID(ctx context.Context, targetID int64, limit int) ([]domain.CheckResult, error)
}

type AgencyRepository interface {
	Create(ctx context.Context, a domain.Agency) (domain.Agency, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Agency, error)
}

type ClientRepository interface {
	Create(ctx context.Context, c domain.Client) (domain.Client, error)
	List(ctx context.Context, agencyID uuid.UUID) ([]domain.Client, error)
	Delete(ctx context.Context, id uuid.UUID, agencyID uuid.UUID) error
}

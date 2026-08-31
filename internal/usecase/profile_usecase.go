package usecase

import (
	"context"
	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type ProfileUsecase interface {
	Me(ctx context.Context, userID uuid.UUID) (domain.User, domain.Agency, error)
}

type profileUsecase struct {
	userRepo   UserRepository
	agencyRepo AgencyRepository
}

func NewProfileUsecase(userRepo UserRepository, agencyRepo AgencyRepository) ProfileUsecase {
	return &profileUsecase{userRepo: userRepo, agencyRepo: agencyRepo}
}

func (p *profileUsecase) Me(ctx context.Context, userID uuid.UUID) (domain.User, domain.Agency, error) {
	user, err := p.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.User{}, domain.Agency{}, err
	}
	agency, err := p.agencyRepo.GetByID(ctx, user.AgencyID)
	if err != nil {
		return domain.User{}, domain.Agency{}, err
	}
	return user, agency, nil
}

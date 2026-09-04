package usecase

import (
	"context"

	"goaconly/internal/domain"
	usecaseAuth "goaconly/internal/usecase/auth"

	"github.com/google/uuid"
)

type TeamUsecase interface {
	AddMember(ctx context.Context, agencyID uuid.UUID, rawEmail, password string, role domain.UserRole) (domain.User, error)
	ListMembers(ctx context.Context, agencyID uuid.UUID) ([]domain.User, error)
}

type teamUsecase struct {
	userRepo UserRepository
	hasher   usecaseAuth.PasswordHasher
}

func NewTeamUsecase(userRepo UserRepository, hasher usecaseAuth.PasswordHasher) TeamUsecase {
	return &teamUsecase{userRepo: userRepo, hasher: hasher}
}

// AddMember создаёт нового сотрудника в УЖЕ существующей agency вызывающего
// (не создаёт новую Agency — этим отличается от Register). Роль owner
// через этот путь намеренно запрещена: единственный owner агентства
// назначается только при Register
func (u *teamUsecase) AddMember(ctx context.Context, agencyID uuid.UUID, rawEmail, password string, role domain.UserRole) (domain.User, error) {
	if role != domain.RoleAdmin && role != domain.RoleViewer {
		return domain.User{}, domain.ErrInvalidRole
	}

	email, err := domain.NewEmail(rawEmail)
	if err != nil {
		return domain.User{}, err
	}

	if len(password) > usecaseAuth.MaxPasswordBytes {
		return domain.User{}, domain.ErrPasswordTooLong
	}

	hash, err := u.hasher.Hash(password)
	if err != nil {
		return domain.User{}, err
	}

	newUser := domain.User{
		Email:        email,
		PasswordHash: hash,
		AgencyID:     agencyID,
		Role:         role,
		IsActive:     true,
	}

	return u.userRepo.Create(ctx, newUser)
}

func (u *teamUsecase) ListMembers(ctx context.Context, agencyID uuid.UUID) ([]domain.User, error) {
	return u.userRepo.ListByAgency(ctx, agencyID)
}

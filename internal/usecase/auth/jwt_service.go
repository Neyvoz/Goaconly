package auth

import (
	"goaconly/internal/domain"

	"github.com/google/uuid"
)

type JWTService interface {
	GenerateAccessToken(userID uuid.UUID, agencyID uuid.UUID, role domain.UserRole, email string) (string, error)
	ValidateAccessToken(tokenString string) (*Claims, error)
}

package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"goaconly/internal/domain"
)

type Claims struct {
	jwt.RegisteredClaims
	UserID   uuid.UUID       `json:"uid"`
	AgencyID uuid.UUID       `json:"aid"`
	Role     domain.UserRole `json:"role"`
	Email    string          `json:"email"`
}

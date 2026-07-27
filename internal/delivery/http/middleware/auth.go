package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"goaconly/internal/domain"
	usecaseAuth "goaconly/internal/usecase/auth"

	"github.com/google/uuid"
)

type contextKey string

const (
	userIDKey   contextKey = "user_id"
	agencyIDKey contextKey = "agency_id"
	roleKey     contextKey = "role"
)

func Auth(jwtService usecaseAuth.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Достать заголовок Authorization
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				responseError(w, http.StatusUnauthorized, errors.New("missing authorization header"))
				return
			}
			// Проверить формат "Bearer <token>"
			const bearerPrefix = "Bearer "
			if !strings.HasPrefix(authHeader, bearerPrefix) {
				responseError(w, http.StatusUnauthorized, errors.New("invalid authorization header format"))
				return
			}
			tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
			// Валидировать токен через jwtService.ValidateAccessToken
			claims, err := jwtService.ValidateAccessToken(tokenString)
			if err != nil {
				responseError(w, http.StatusUnauthorized, errors.New("invalid or expired token"))
				return
			}
			// Кладём в контекст всё, что нужно для multi-tenant изоляции:
			// UserID — кто именно сделал запрос (для аудита);
			// AgencyID — главный фильтр изоляции данных между тенантами;
			// Role — для проверки прав (owner/admin/viewer) в конкретных handler'ах.
			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, agencyIDKey, claims.AgencyID)
			ctx = context.WithValue(ctx, roleKey, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("user id not found in context")
	}
	return userID, nil
}

func GetAgencyIDFromContext(ctx context.Context) (uuid.UUID, error) {
	agencyID, ok := ctx.Value(agencyIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, errors.New("agency id not found in context")
	}
	return agencyID, nil
}

func GetRoleFromContext(ctx context.Context) (domain.UserRole, error) {
	role, ok := ctx.Value(roleKey).(domain.UserRole)
	if !ok {
		return "", errors.New("role not found in context")
	}
	return role, nil
}

package domain

import "errors"

// Доменные ошибки — не содержат деталей инфраструктуры.
// Слой usecase возвращает именно их, delivery — транслирует в HTTP-коды.
var (
	ErrTargetNotFound       = errors.New("target not found")
	ErrTargetExists         = errors.New("target with this URL already exists")
	ErrUserNotFound         = errors.New("user not found")
	ErrInvalidInterval      = errors.New("check interval must be between 1 and 1440 minutes")
	ErrTariffLimitReached   = errors.New("tariff plan target limit reached")
	ErrNoCertificate        = errors.New("no TLS certificates in response")
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidEmail         = errors.New("invalid email format")
	ErrPasswordTooLong      = errors.New("password must not exceed 72 bytes")
	ErrPasswordTooShort     = errors.New("password must be at least 8 bytes")
	ErrTokenExpired         = errors.New("access token has expired")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrAgencyNotFound       = errors.New("agency not found")
	ErrClientNotFound       = errors.New("client not found")
	ErrDuplicateSlug        = errors.New("slug already exists")
	ErrInvalidRole          = errors.New("invalid role")
)

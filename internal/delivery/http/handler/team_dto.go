package handler

import (
	"goaconly/internal/domain"
	"time"
)

// AddTeamMemberRequest — тело запроса на добавление сотрудника в агентство.
type ADdTeamMembeerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type TeamMemberResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

func toTeamMemberResponse(u domain.User) TeamMemberResponse {
	return TeamMemberResponse{
		ID:        u.ID.String(),
		Email:     u.Email.String(),
		Role:      string(u.Role),
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}
}

package handler

import (
	"errors"
	"net/http"
	"time"

	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/usecase"
)

type MeResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	AgencyID    string `json:"agency_id"`
	AgencyName  string `json:"agency_name"`
	MemberSince string `json:"member_since"`
}

type ProfileHandler struct {
	uc usecase.ProfileUsecase
}

func NewProfileHandler(uc usecase.ProfileUsecase) *ProfileHandler {
	return &ProfileHandler{uc: uc}
}

func (h *ProfileHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	user, agency, err := h.uc.Me(r.Context(), userID)
	if err != nil {
		responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		return
	}

	responseJSON(w, http.StatusOK, MeResponse{
		ID:          user.ID.String(),
		Email:       user.Email.String(),
		Role:        string(user.Role),
		AgencyID:    agency.ID.String(),
		AgencyName:  agency.Name,
		MemberSince: user.CreatedAt.Format(time.RFC3339),
	})
}

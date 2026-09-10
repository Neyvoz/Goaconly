package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/domain"
	"goaconly/internal/usecase"
)

type TeamHandler struct {
	uc usecase.TeamUsecase
}

func NewTeamHandler(uc usecase.TeamUsecase) *TeamHandler {
	return &TeamHandler{uc: uc}
}

// AddMember — POST /api/v1/team/members
func (h *TeamHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req ADdTeamMembeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
		return
	}

	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	member, err := h.uc.AddMember(r.Context(), agencyID, req.Email, req.Password, domain.UserRole(req.Role))
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRole):
			responseError(w, http.StatusUnprocessableEntity, err)
		case errors.Is(err, domain.ErrInvalidEmail):
			responseError(w, http.StatusUnprocessableEntity, err)
		case errors.Is(err, domain.ErrUserAlreadyExists):
			responseError(w, http.StatusConflict, err)
		case errors.Is(err, domain.ErrPasswordTooLong):
			responseError(w, http.StatusUnprocessableEntity, err)
		default:
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}
	responseJSON(w, http.StatusOK, toTeamMemberResponse(member))

}

// ListMembers — GET /api/v1/team/members
func (h *TeamHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	members, err := h.uc.ListMembers(r.Context(), agencyID)
	if err != nil {
		responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		return
	}

	items := make([]TeamMemberResponse, len(members))
	for i, m := range members {
		items[i] = toTeamMemberResponse(m)
	}
	responseJSON(w, http.StatusOK, items)
}

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/domain"
	"goaconly/internal/usecase"

	"github.com/google/uuid"
)

type ClientHandler struct {
	uc usecase.ClientUsecase
}

func NewClientHandler(uc usecase.ClientUsecase) *ClientHandler {
	return &ClientHandler{uc: uc}
}

func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
		return
	}

	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	client, err := h.uc.Create(r.Context(), agencyID, req.Name)
	if err != nil {
		responseError(w, http.StatusUnprocessableEntity, err)
		return
	}

	responseJSON(w, http.StatusCreated, toClientResponse(client))
}

func (h *ClientHandler) List(w http.ResponseWriter, r *http.Request) {
	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	clients, err := h.uc.List(r.Context(), agencyID)
	if err != nil {
		responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		return
	}

	items := make([]ClientResponse, len(clients))
	for i, c := range clients {
		items[i] = toClientResponse(c)
	}
	responseJSON(w, http.StatusOK, items)
}

func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	clientID, err := uuid.Parse(idParam)
	if err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid client id"))
		return
	}

	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	if err := h.uc.Delete(r.Context(), agencyID, clientID); err != nil {
		switch {
		case errors.Is(err, domain.ErrClientNotFound):
			responseError(w, http.StatusNotFound, err)
		default:
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

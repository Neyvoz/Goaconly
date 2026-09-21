package handler

import (
	"encoding/json"
	"errors"
	"goaconly/internal/delivery/http/middleware"
	"goaconly/internal/domain"
	"goaconly/internal/usecase"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"
)

// TargetHandler — HTTP-обёртка над бизнес-логикой TargetUsecase.
// Не содержит бизнес-правил — только парсинг запроса, вызов usecase,
// маппинг ошибок в HTTP-статусы и сериализацию ответа.
type TargetHandler struct {
	uc     usecase.TargetUsecase
	logger *slog.Logger
}

// NewTargetHandler — конструктор, через который main.go внедряет зависимость
func NewTargetHandler(uc usecase.TargetUsecase, logger *slog.Logger) *TargetHandler {
	return &TargetHandler{uc: uc, logger: logger}
}

// Create — POST /api/v1/targets
// Создаёт новую цель мониторинга для текущего пользователя.
func (h *TargetHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
		return
	}

	clientID, err := uuid.Parse(req.ClientID)
	if err != nil {
		responseError(w, http.StatusBadRequest, errors.New("client_id must be a valid UUID"))
		return
	}

	// Валидация ФОРМАТА (не бизнес-правил) — задача хендлера
	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		responseError(w, http.StatusBadRequest, errors.New("url must be a valid http/https URL"))
		return
	}

	// agencyID — "кто спрашивает", из JWT, подделать нельзя.
	// userID — "кто конкретно нажал кнопку", для аудита CreatedByUserID.
	// Оба значения берутся ТОЛЬКО из контекста, никогда из тела запроса.
	agencyID, err := middleware.GetAgencyIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	userID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	target, err := h.uc.Create(r.Context(), agencyID, clientID, userID, req.URL, req.KeywordToFind, req.CheckIntervalMin)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInterval):
			responseError(w, http.StatusUnprocessableEntity, err)
		case errors.Is(err, domain.ErrTargetExists):
			responseError(w, http.StatusConflict, err)
		case errors.Is(err, domain.ErrTargetExists):
			responseError(w, http.StatusConflict, err)
		default:
			h.logger.Error("target create failed", "error", err)
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}

	responseJSON(w, http.StatusCreated, toTargetResponse(target))
}

// GetByID — GET /api/v1/targets/{id}
// Возвращает одну цель мониторинга по её ID, если она принадлежит
// текущему пользователю.
func (h *TargetHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	targetID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid target id"))
		return
	}
	agencyID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	target, err := h.uc.GetByID(r.Context(), agencyID, targetID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTargetNotFound):
			responseError(w, http.StatusNotFound, err)
		default:
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}
	responseJSON(w, http.StatusOK, toTargetResponse(target))
}

// List — GET /api/v1/targets?limit=20&offset=0
// Возвращает страницу целей мониторинга текущего пользователя с пагинацией.
func (h *TargetHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)

	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	agencyID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	var clientID *uuid.UUID
	if raw := r.URL.Query().Get("client_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err == nil {
			responseError(w, http.StatusBadRequest, errors.New("client_id must be a valid UUID"))
			return
		}
		clientID = &parsed
	}
	targets, total, err := h.uc.List(r.Context(), agencyID, clientID, limit, offset)
	if err != nil {
		responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		return
	}
	items := make([]TargetResponse, len(targets))
	for i, t := range targets {
		items[i] = toTargetResponse(t)
	}
	responseJSON(w, http.StatusOK, ListResponse{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

// Update — PUT /api/v1/targets/{id}
// Обновляет редактируемые поля цели мониторинга (URL, ключевое слово,
// интервал проверки), если она принадлежит текущему пользователю.
func (h *TargetHandler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	targetID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid target id"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateTargetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
		return
	}
	parsedURL, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		responseError(w, http.StatusBadRequest, errors.New("url must be a valid http/https URL"))
		return
	}
	agencyID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}

	target, err := h.uc.Update(r.Context(), agencyID, targetID, req.URL, req.KeywordToFind, req.CheckIntervalMin)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTargetNotFound):
			responseError(w, http.StatusNotFound, err)
		case errors.Is(err, domain.ErrInvalidInterval):
			responseError(w, http.StatusUnprocessableEntity, err)
		default:
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}
	responseJSON(w, http.StatusOK, toTargetResponse(target))
}

// Delete — DELETE /api/v1/targets/{id}
// Удаляет цель мониторинга по ID, если она принадлежит текущему пользователю.
func (h *TargetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	targetID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		responseError(w, http.StatusBadRequest, errors.New("invalid target id"))
		return
	}
	agencyID, err := middleware.GetUserIDFromContext(r.Context())
	if err != nil {
		responseError(w, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	err = h.uc.Delete(r.Context(), agencyID, targetID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTargetNotFound):
			responseError(w, http.StatusNotFound, err)
		default:
			responseError(w, http.StatusInternalServerError, errors.New("internal server error"))
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

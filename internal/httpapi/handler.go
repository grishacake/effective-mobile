package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"subscriptions-service/internal/domain"
	"subscriptions-service/internal/service"
	"subscriptions-service/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	logger *slog.Logger
	svc    *service.SubscriptionService
}

func NewHandler(logger *slog.Logger, svc *service.SubscriptionService) *Handler {
	return &Handler{
		logger: logger,
		svc:    svc,
	}
}

type subscriptionRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

type subscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req subscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	sub, err := requestToDomain(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Create(r.Context(), sub); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, domainToResponse(sub))
}

func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	sub, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeNotFoundIfNeeded(w, err)
		return
	}

	writeJSON(w, http.StatusOK, domainToResponse(sub))
}

func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	var userID *uuid.UUID
	if value := r.URL.Query().Get("user_id"); value != "" {
		parsed, err := uuid.Parse(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		userID = &parsed
	}

	var serviceName *string
	if value := r.URL.Query().Get("service_name"); value != "" {
		serviceName = &value
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	subs, err := h.svc.List(r.Context(), userID, serviceName, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := make([]subscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		subCopy := sub
		resp = append(resp, domainToResponse(&subCopy))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":  resp,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req subscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	sub, err := requestToDomain(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sub.ID = id

	if err := h.svc.Update(r.Context(), sub); err != nil {
		writeNotFoundIfNeeded(w, err)
		return
	}

	writeJSON(w, http.StatusOK, domainToResponse(sub))
}

func (h *Handler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeNotFoundIfNeeded(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) CalculateTotal(w http.ResponseWriter, r *http.Request) {
	from, err := utils.ParseMonth(r.URL.Query().Get("from"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from date")
		return
	}

	to, err := utils.ParseMonth(r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid to date")
		return
	}

	var userID *uuid.UUID
	if value := r.URL.Query().Get("user_id"); value != "" {
		parsed, err := uuid.Parse(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		userID = &parsed
	}

	var serviceName *string
	if value := r.URL.Query().Get("service_name"); value != "" {
		serviceName = &value
	}

	total, err := h.svc.CalculateTotal(r.Context(), domain.TotalRequest{
		From:        from,
		To:          to,
		UserID:      userID,
		ServiceName: serviceName,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total":        total,
		"from":         utils.FormatMonth(from),
		"to":           utils.FormatMonth(to),
		"user_id":      userID,
		"service_name": serviceName,
	})
}

func requestToDomain(req subscriptionRequest) (*domain.Subscription, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("user_id must be valid UUID")
	}

	startDate, err := utils.ParseMonth(req.StartDate)
	if err != nil {
		return nil, err
	}

	var endDate *timeHolder
	if req.EndDate != nil && *req.EndDate != "" {
		t, err := utils.ParseMonth(*req.EndDate)
		if err != nil {
			return nil, errors.New("end_date must be in MM-YYYY format")
		}
		endDate = &timeHolder{value: t}
	}

	sub := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
	}

	if endDate != nil {
		sub.EndDate = &endDate.value
	}

	return sub, nil
}

type timeHolder struct {
	value time.Time
}

func domainToResponse(sub *domain.Subscription) subscriptionResponse {
	resp := subscriptionResponse{
		ID:          sub.ID.String(),
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID.String(),
		StartDate:   utils.FormatMonth(sub.StartDate),
	}

	if sub.EndDate != nil {
		formatted := utils.FormatMonth(*sub.EndDate)
		resp.EndDate = &formatted
	}

	return resp
}

func writeNotFoundIfNeeded(w http.ResponseWriter, err error) {
	if service.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "subscription not found")
		return
	}

	writeError(w, http.StatusBadRequest, err.Error())
}

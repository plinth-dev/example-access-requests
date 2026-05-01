// Package handlers exposes the access_requests service over HTTP.
// Handlers are thin — parse, call the service, write JSON. All authz /
// audit / business rules live a layer down.
package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	apperrors "github.com/plinth-dev/sdk-go/errors"
	"github.com/plinth-dev/sdk-go/paginate"

	"github.com/plinth-dev/example-access-requests/access-requests-api/internal/middleware"
	"github.com/plinth-dev/example-access-requests/access-requests-api/internal/repository"
	"github.com/plinth-dev/example-access-requests/access-requests-api/internal/service"
)

type AccessRequests struct {
	svc *service.AccessRequests
}

func NewAccessRequests(svc *service.AccessRequests) *AccessRequests {
	return &AccessRequests{svc: svc}
}

func (h *AccessRequests) Mount(r chi.Router) {
	r.Route("/access-requests", func(r chi.Router) {
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Get("/{id}", h.get)
		r.Post("/{id}/approve", h.approve)
		r.Post("/{id}/deny", h.deny)
	})
}

// ── request DTOs ─────────────────────────────────────────────────

type createReq struct {
	Purpose       string `json:"purpose"`
	Scope         string `json:"scope"`
	Justification string `json:"justification"`
}

func (c createReq) validate() error {
	fields := map[string]string{}
	if c.Purpose == "" {
		fields["purpose"] = "required"
	} else if len(c.Purpose) > 200 {
		fields["purpose"] = "too long (max 200)"
	}
	if c.Scope == "" {
		fields["scope"] = "required"
	} else if len(c.Scope) > 200 {
		fields["scope"] = "too long (max 200)"
	}
	if c.Justification == "" {
		fields["justification"] = "required"
	} else if len(c.Justification) > 2000 {
		fields["justification"] = "too long (max 2000)"
	}
	if len(fields) > 0 {
		return apperrors.Validation("validation failed", fields)
	}
	return nil
}

type approveReq struct {
	ExpiresAt time.Time `json:"expiresAt"`
	Reason    string    `json:"reason,omitempty"`
}

func (a approveReq) validate() error {
	fields := map[string]string{}
	if a.ExpiresAt.IsZero() {
		fields["expiresAt"] = "required"
	} else if a.ExpiresAt.Before(time.Now()) {
		fields["expiresAt"] = "must be in the future"
	} else if a.ExpiresAt.After(time.Now().Add(30 * 24 * time.Hour)) {
		fields["expiresAt"] = "must be within 30 days"
	}
	if len(a.Reason) > 1000 {
		fields["reason"] = "too long (max 1000)"
	}
	if len(fields) > 0 {
		return apperrors.Validation("validation failed", fields)
	}
	return nil
}

type denyReq struct {
	Reason string `json:"reason"`
}

func (d denyReq) validate() error {
	fields := map[string]string{}
	if d.Reason == "" {
		fields["reason"] = "required"
	} else if len(d.Reason) > 1000 {
		fields["reason"] = "too long (max 1000)"
	}
	if len(fields) > 0 {
		return apperrors.Validation("validation failed", fields)
	}
	return nil
}

// ── handlers ─────────────────────────────────────────────────────

func (h *AccessRequests) create(w http.ResponseWriter, r *http.Request) {
	var body createReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apperrors.SetError(r, apperrors.Validation("invalid JSON body", nil))
		return
	}
	if err := body.validate(); err != nil {
		apperrors.SetError(r, err)
		return
	}

	ac, err := middleware.AuthFromContext(r.Context())
	if err != nil {
		apperrors.SetError(r, err)
		return
	}

	ar, err := h.svc.Create(r.Context(), ac, body.Purpose, body.Scope, body.Justification)
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	writeJSON(w, http.StatusCreated, ar)
}

func (h *AccessRequests) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ac, err := middleware.AuthFromContext(r.Context())
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	ar, err := h.svc.Get(r.Context(), ac, id)
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	writeJSON(w, http.StatusOK, ar)
}

func (h *AccessRequests) approve(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body approveReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apperrors.SetError(r, apperrors.Validation("invalid JSON body", nil))
		return
	}
	if err := body.validate(); err != nil {
		apperrors.SetError(r, err)
		return
	}
	ac, err := middleware.AuthFromContext(r.Context())
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	var reason *string
	if body.Reason != "" {
		reason = &body.Reason
	}
	ar, err := h.svc.Approve(r.Context(), ac, id, body.ExpiresAt, reason)
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	writeJSON(w, http.StatusOK, ar)
}

func (h *AccessRequests) deny(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body denyReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apperrors.SetError(r, apperrors.Validation("invalid JSON body", nil))
		return
	}
	if err := body.validate(); err != nil {
		apperrors.SetError(r, err)
		return
	}
	ac, err := middleware.AuthFromContext(r.Context())
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	ar, err := h.svc.Deny(r.Context(), ac, id, body.Reason)
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	writeJSON(w, http.StatusOK, ar)
}

func (h *AccessRequests) list(w http.ResponseWriter, r *http.Request) {
	ac, err := middleware.AuthFromContext(r.Context())
	if err != nil {
		apperrors.SetError(r, err)
		return
	}

	q := r.URL.Query()
	pg, err := paginate.FromQuery(q, []string{"purpose", "scope", "status", "created_at", "updated_at", "decided_at"})
	if err != nil {
		apperrors.SetError(r, apperrors.Validation("invalid pagination", map[string]string{"_root": err.Error()}))
		return
	}

	params := repository.ListParams{
		Pagination: pg,
		Search:     q.Get("q"),
		Status:     q.Get("status"),
	}

	page, err := h.svc.List(r.Context(), ac, params)
	if err != nil {
		apperrors.SetError(r, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

// ── helpers ──────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

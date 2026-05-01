// Package repository owns SQL access. Hand-written pgx queries —
// straightforward enough for a single-resource example that we don't need
// sqlc's code generation step.
package repository

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	apperrors "github.com/plinth-dev/sdk-go/errors"
	"github.com/plinth-dev/sdk-go/paginate"
)

// Status is the access-request lifecycle state. Approved and denied are
// terminal — once decided, status doesn't change again.
type Status string

const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusDenied   Status = "denied"
)

// AccessRequest mirrors the SQL row 1:1.
type AccessRequest struct {
	ID             string     `json:"id"`
	RequesterID    string     `json:"requesterId"`
	Purpose        string     `json:"purpose"`
	Scope          string     `json:"scope"`
	Justification  string     `json:"justification"`
	Status         Status     `json:"status"`
	ApproverID     *string    `json:"approverId,omitempty"`
	DecidedAt      *time.Time `json:"decidedAt,omitempty"`
	DecisionReason *string    `json:"decisionReason,omitempty"`
	ExpiresAt      *time.Time `json:"expiresAt,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type AccessRequestsRepo struct {
	pool *pgxpool.Pool
}

func NewAccessRequestsRepo(pool *pgxpool.Pool) *AccessRequestsRepo {
	return &AccessRequestsRepo{pool: pool}
}

const cols = "id, requester_id, purpose, scope, justification, status, approver_id, decided_at, decision_reason, expires_at, created_at, updated_at"

func scanRow(row pgx.Row, ar *AccessRequest) error {
	return row.Scan(
		&ar.ID, &ar.RequesterID, &ar.Purpose, &ar.Scope, &ar.Justification,
		&ar.Status, &ar.ApproverID, &ar.DecidedAt, &ar.DecisionReason,
		&ar.ExpiresAt, &ar.CreatedAt, &ar.UpdatedAt,
	)
}

// Create inserts a new pending access request. Server generates id +
// timestamps; status defaults to "pending".
func (r *AccessRequestsRepo) Create(ctx context.Context, requesterID, purpose, scope, justification string) (AccessRequest, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	const q = `
		INSERT INTO access_requests (id, requester_id, purpose, scope, justification, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'pending', $6, $6)
		RETURNING ` + cols
	var ar AccessRequest
	if err := scanRow(r.pool.QueryRow(ctx, q, id, requesterID, purpose, scope, justification, now), &ar); err != nil {
		return AccessRequest{}, apperrors.Wrap(err, apperrors.CodeInternal, "create access_request")
	}
	return ar, nil
}

func (r *AccessRequestsRepo) Get(ctx context.Context, id string) (AccessRequest, error) {
	const q = `SELECT ` + cols + ` FROM access_requests WHERE id = $1`
	var ar AccessRequest
	err := scanRow(r.pool.QueryRow(ctx, q, id), &ar)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccessRequest{}, apperrors.NotFound("AccessRequest", id)
	}
	if err != nil {
		return AccessRequest{}, apperrors.Wrap(err, apperrors.CodeInternal, "get access_request")
	}
	return ar, nil
}

// DecideParams carries the inputs for an approve/deny transition.
type DecideParams struct {
	ApproverID string
	NewStatus  Status
	ExpiresAt  *time.Time // required for approve, ignored for deny
	Reason     *string
}

// Decide atomically transitions a pending request to approved or denied.
// The `WHERE status = 'pending'` guard prevents double-decision races.
func (r *AccessRequestsRepo) Decide(ctx context.Context, id string, p DecideParams) (AccessRequest, error) {
	if p.NewStatus != StatusApproved && p.NewStatus != StatusDenied {
		return AccessRequest{}, apperrors.Wrap(errors.New("invalid status"), apperrors.CodeInternal, "decide access_request")
	}
	now := time.Now().UTC()
	const q = `
		UPDATE access_requests
		SET status = $2,
		    approver_id = $3,
		    decided_at = $4,
		    decision_reason = $5,
		    expires_at = $6,
		    updated_at = $4
		WHERE id = $1 AND status = 'pending'
		RETURNING ` + cols
	var ar AccessRequest
	err := scanRow(r.pool.QueryRow(ctx, q, id, p.NewStatus, p.ApproverID, now, p.Reason, p.ExpiresAt), &ar)
	if errors.Is(err, pgx.ErrNoRows) {
		// Either the row doesn't exist or it's already decided.
		existing, exErr := r.Get(ctx, id)
		if exErr != nil {
			return AccessRequest{}, exErr
		}
		return AccessRequest{}, apperrors.Conflict(
			"AccessRequest %s is already %s; only pending requests can be decided",
			id, existing.Status,
		)
	}
	if err != nil {
		return AccessRequest{}, apperrors.Wrap(err, apperrors.CodeInternal, "decide access_request")
	}
	return ar, nil
}

// ListParams mirrors what parseTableSearchParams emits on the TS side.
type ListParams struct {
	Pagination  paginate.Pagination
	Search      string
	Status      string
	RequesterID string // empty means "any requester"
}

// List returns a paginated set in offset mode.
func (r *AccessRequestsRepo) List(ctx context.Context, p ListParams) (paginate.Page[AccessRequest], error) {
	whereClauses := []string{"1 = 1"}
	args := []any{}

	if p.Search != "" {
		args = append(args, "%"+p.Search+"%")
		whereClauses = append(whereClauses, "(purpose ILIKE $"+strconv.Itoa(len(args))+" OR scope ILIKE $"+strconv.Itoa(len(args))+")")
	}
	if p.Status != "" {
		args = append(args, p.Status)
		whereClauses = append(whereClauses, "status = $"+strconv.Itoa(len(args)))
	}
	if p.RequesterID != "" {
		args = append(args, p.RequesterID)
		whereClauses = append(whereClauses, "requester_id = $"+strconv.Itoa(len(args)))
	}
	where := joinAnd(whereClauses)
	orderBy := allowedSort(p.Pagination.SortBy, p.Pagination.SortOrder)

	limit := int64(p.Pagination.PageSize)
	offset := int64(p.Pagination.Page-1) * int64(p.Pagination.PageSize)
	args = append(args, limit, offset)

	listQuery := "SELECT " + cols + " FROM access_requests WHERE " + where +
		" ORDER BY " + orderBy + " LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))
	countQuery := "SELECT COUNT(*) FROM access_requests WHERE " + where

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return paginate.Page[AccessRequest]{}, apperrors.Wrap(err, apperrors.CodeInternal, "list access_requests")
	}
	defer rows.Close()

	out := []AccessRequest{}
	for rows.Next() {
		var ar AccessRequest
		if err := scanRow(rows, &ar); err != nil {
			return paginate.Page[AccessRequest]{}, apperrors.Wrap(err, apperrors.CodeInternal, "scan access_request")
		}
		out = append(out, ar)
	}
	if err := rows.Err(); err != nil {
		return paginate.Page[AccessRequest]{}, apperrors.Wrap(err, apperrors.CodeInternal, "iterate access_requests")
	}

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args[:len(args)-2]...).Scan(&total); err != nil {
		return paginate.Page[AccessRequest]{}, apperrors.Wrap(err, apperrors.CodeInternal, "count access_requests")
	}
	return paginate.NewOffsetPage(out, p.Pagination, total), nil
}

func allowedSort(column string, order paginate.SortOrder) string {
	col := "created_at"
	switch column {
	case "purpose", "scope", "status", "created_at", "updated_at", "decided_at":
		col = column
	}
	dir := "DESC"
	if order == paginate.SortAsc {
		dir = "ASC"
	}
	return col + " " + dir
}

func joinAnd(parts []string) string {
	if len(parts) == 0 {
		return "1 = 1"
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += " AND " + p
	}
	return out
}

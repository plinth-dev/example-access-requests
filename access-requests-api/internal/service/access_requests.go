// Package service is the business-logic layer. Authz checks happen
// here, not in handlers — service is the only layer that knows what
// "decide an already-decided request" means semantically.
package service

import (
	"context"
	"time"

	"github.com/plinth-dev/sdk-go/audit"
	"github.com/plinth-dev/sdk-go/authz"
	apperrors "github.com/plinth-dev/sdk-go/errors"

	"github.com/plinth-dev/example-access-requests/access-requests-api/internal/repository"
)

// AuthContext carries the resolved principal for the current request.
type AuthContext struct {
	UserID  string
	Roles   []string
	JWT     string
	TraceID string
}

type AccessRequests struct {
	repo  *repository.AccessRequestsRepo
	authz *authz.Client
	audit *audit.Publisher
}

func NewAccessRequests(repo *repository.AccessRequestsRepo, authzClient *authz.Client, auditPublisher *audit.Publisher) *AccessRequests {
	return &AccessRequests{
		repo:  repo,
		authz: authzClient,
		audit: auditPublisher,
	}
}

// Create requires the principal to have the "create" action on the
// AccessRequest kind. The requester is always the calling user — even
// admins can't proxy-request on someone else's behalf without an explicit
// "request_for" policy (out of scope here).
func (s *AccessRequests) Create(ctx context.Context, ac AuthContext, purpose, scope, justification string) (repository.AccessRequest, error) {
	d := s.authz.CheckAction(ctx, principalOf(ac), resourceOf("", nil), "create")
	if !d.Allowed {
		return repository.AccessRequest{}, apperrors.PermissionDenied("create access_request")
	}

	ar, err := s.repo.Create(ctx, ac.UserID, purpose, scope, justification)
	if err != nil {
		return repository.AccessRequest{}, err
	}

	s.emitAudit(ctx, ac, ar.ID, "access_request.created", audit.OutcomeSuccess, nil, map[string]any{
		"requesterId":   ar.RequesterID,
		"purpose":       ar.Purpose,
		"scope":         ar.Scope,
		"justification": ar.Justification,
	})
	return ar, nil
}

// Get is read-protected; Cerbos may scope visibility to ownership or
// to the approver/admin role.
func (s *AccessRequests) Get(ctx context.Context, ac AuthContext, id string) (repository.AccessRequest, error) {
	ar, err := s.repo.Get(ctx, id)
	if err != nil {
		return repository.AccessRequest{}, err
	}
	d := s.authz.CheckAction(ctx, principalOf(ac), resourceOf(ar.ID, &ar), "read")
	if !d.Allowed {
		// Treat unauthorized reads as 404 so existence isn't leaked.
		return repository.AccessRequest{}, apperrors.NotFound("AccessRequest", id)
	}
	return ar, nil
}

// Approve transitions a pending request to "approved" with a required
// expiry. Idempotent for already-approved-by-the-same-approver in the
// sense that the database guard returns Conflict — surface that to the
// caller; don't silently retry.
func (s *AccessRequests) Approve(ctx context.Context, ac AuthContext, id string, expiresAt time.Time, reason *string) (repository.AccessRequest, error) {
	return s.decide(ctx, ac, id, repository.StatusApproved, &expiresAt, reason)
}

// Deny transitions a pending request to "denied". Reason is required by
// the handler-level validator; the repo accepts a pointer for symmetry.
func (s *AccessRequests) Deny(ctx context.Context, ac AuthContext, id string, reason string) (repository.AccessRequest, error) {
	return s.decide(ctx, ac, id, repository.StatusDenied, nil, &reason)
}

func (s *AccessRequests) decide(
	ctx context.Context,
	ac AuthContext,
	id string,
	newStatus repository.Status,
	expiresAt *time.Time,
	reason *string,
) (repository.AccessRequest, error) {
	existing, err := s.repo.Get(ctx, id)
	if err != nil {
		return repository.AccessRequest{}, err
	}
	d := s.authz.CheckAction(ctx, principalOf(ac), resourceOf(existing.ID, &existing), "decide")
	if !d.Allowed {
		return repository.AccessRequest{}, apperrors.PermissionDenied("decide access_request")
	}

	updated, err := s.repo.Decide(ctx, id, repository.DecideParams{
		ApproverID: ac.UserID,
		NewStatus:  newStatus,
		ExpiresAt:  expiresAt,
		Reason:     reason,
	})
	if err != nil {
		return repository.AccessRequest{}, err
	}

	action := "access_request.approved"
	if newStatus == repository.StatusDenied {
		action = "access_request.denied"
	}
	s.emitAudit(ctx, ac, updated.ID, action, audit.OutcomeSuccess,
		map[string]any{"status": existing.Status},
		map[string]any{
			"status":          updated.Status,
			"approverId":      updated.ApproverID,
			"decidedAt":       updated.DecidedAt,
			"decisionReason":  updated.DecisionReason,
			"expiresAt":       updated.ExpiresAt,
		},
	)
	return updated, nil
}

// List enforces "list" on the kind and lets Cerbos's row-level filters
// hide rows the principal isn't allowed to see. The repo's RequesterID
// filter narrows the SQL upfront for non-approver principals.
func (s *AccessRequests) List(ctx context.Context, ac AuthContext, params repository.ListParams) (any, error) {
	d := s.authz.CheckAction(ctx, principalOf(ac), resourceOf("", nil), "list")
	if !d.Allowed {
		return nil, apperrors.PermissionDenied("list access_requests")
	}

	// Non-privileged callers may only list their own requests. The check
	// here is structural, not policy-driven: privileged roles see all
	// rows, requesters see their own. Cerbos still policy-checks on read
	// of any specific row.
	if !hasAnyRole(ac.Roles, "approver", "admin") {
		params.RequesterID = ac.UserID
	}
	return s.repo.List(ctx, params)
}

// ── helpers ──────────────────────────────────────────────────────

func principalOf(ac AuthContext) authz.Principal {
	return authz.Principal{
		ID:    ac.UserID,
		Roles: ac.Roles,
		AuxData: &authz.AuxData{
			JWT: ac.JWT,
		},
	}
}

func resourceOf(id string, ar *repository.AccessRequest) authz.Resource {
	r := authz.Resource{Kind: "AccessRequest", ID: id}
	if ar != nil {
		r.Attributes = map[string]any{
			"requester_id": ar.RequesterID,
			"status":       string(ar.Status),
		}
	}
	return r
}

func hasAnyRole(roles []string, want ...string) bool {
	for _, r := range roles {
		for _, w := range want {
			if r == w {
				return true
			}
		}
	}
	return false
}

func (s *AccessRequests) emitAudit(
	ctx context.Context,
	ac AuthContext,
	resourceID string,
	action string,
	outcome audit.Outcome,
	before, after map[string]any,
) {
	ev := audit.Event{
		Action:  action,
		Outcome: outcome,
		Actor: audit.Actor{
			ID:    ac.UserID,
			Type:  "user",
			Roles: ac.Roles,
		},
		Resource: audit.Resource{
			Kind: "AccessRequest",
			ID:   resourceID,
		},
		Before:  before,
		After:   after,
		TraceID: ac.TraceID,
	}
	s.audit.Publish(ctx, ev)
}

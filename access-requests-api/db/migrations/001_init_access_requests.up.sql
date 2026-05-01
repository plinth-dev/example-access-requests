-- Initial access_requests schema. Models the canonical "engineer requests
-- temporary production access; an approver decides; expiry is enforced"
-- internal-tool flow.
--
-- State machine:
--   pending  ──approve──▶  approved (with expires_at)
--   pending  ──deny─────▶  denied
-- Approved and denied are terminal — once decided, no further mutation.

CREATE TABLE access_requests (
    id              text        PRIMARY KEY,
    requester_id    text        NOT NULL,
    purpose         text        NOT NULL,
    scope           text        NOT NULL,
    justification   text        NOT NULL,
    status          text        NOT NULL CHECK (status IN ('pending', 'approved', 'denied')) DEFAULT 'pending',
    approver_id     text,
    decided_at      timestamptz,
    decision_reason text,
    expires_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX access_requests_requester_idx ON access_requests (requester_id);
CREATE INDEX access_requests_status_idx    ON access_requests (status);
CREATE INDEX access_requests_created_idx   ON access_requests (created_at DESC);

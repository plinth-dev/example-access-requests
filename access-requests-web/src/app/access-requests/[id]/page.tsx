import { Can, PermissionsProvider } from "@plinth-dev/authz-react";
import { FormField, FormWrapper } from "@plinth-dev/forms/client";
import { notFound } from "next/navigation";

import { accessRequestsApi } from "@/lib/api-client";
import { requireAuth } from "@/lib/auth";
import { accessRequestPermissionMap } from "@/lib/authz";

import { approveRequest, denyRequest } from "../actions";
import type { AccessRequest } from "../types";

const STATUS_BG: Record<AccessRequest["status"], string> = {
  pending: "#fde68a55",
  approved: "#86efac55",
  denied: "#fca5a555",
};

function defaultExpiresAt(): string {
  // 24 hours from now, formatted for <input type="datetime-local">.
  const d = new Date(Date.now() + 24 * 60 * 60 * 1000);
  d.setSeconds(0, 0);
  return d.toISOString().slice(0, 16);
}

export default async function RequestDetail({ params }: { params: Promise<{ id: string }> }) {
  const user = await requireAuth();
  const { id } = await params;

  const [reqRes, permissions] = await Promise.all([
    accessRequestsApi().get<AccessRequest>(`/access-requests/${encodeURIComponent(id)}`),
    accessRequestPermissionMap(user, id),
  ]);

  if (!reqRes.success || !reqRes.data) {
    if (reqRes.error?.code === "not_found") notFound();
    return (
      <p className="text-sm" style={{ color: "var(--muted)" }}>
        Failed to load: {reqRes.error?.message ?? "unknown"}
      </p>
    );
  }
  const ar = reqRes.data;

  return (
    <PermissionsProvider permissions={permissions}>
      <div className="space-y-6 max-w-2xl">
        <header className="space-y-2">
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-semibold">{ar.purpose}</h1>
            <span
              className="px-2 py-0.5 rounded text-xs"
              style={{ background: STATUS_BG[ar.status] }}
            >
              {ar.status}
            </span>
          </div>
        </header>

        <dl className="grid grid-cols-[8rem_1fr] gap-y-2 text-sm">
          <dt style={{ color: "var(--muted)" }}>Scope</dt>
          <dd>{ar.scope}</dd>
          <dt style={{ color: "var(--muted)" }}>Justification</dt>
          <dd className="whitespace-pre-wrap">{ar.justification}</dd>
          <dt style={{ color: "var(--muted)" }}>Requester</dt>
          <dd>
            <code>{ar.requesterId}</code>
          </dd>
          <dt style={{ color: "var(--muted)" }}>Filed</dt>
          <dd>{new Date(ar.createdAt).toLocaleString()}</dd>
          {ar.status !== "pending" && (
            <>
              <dt style={{ color: "var(--muted)" }}>Approver</dt>
              <dd>
                <code>{ar.approverId ?? "—"}</code>
              </dd>
              <dt style={{ color: "var(--muted)" }}>Decided at</dt>
              <dd>{ar.decidedAt ? new Date(ar.decidedAt).toLocaleString() : "—"}</dd>
              {ar.decisionReason && (
                <>
                  <dt style={{ color: "var(--muted)" }}>Reason</dt>
                  <dd className="whitespace-pre-wrap">{ar.decisionReason}</dd>
                </>
              )}
              {ar.expiresAt && (
                <>
                  <dt style={{ color: "var(--muted)" }}>Expires</dt>
                  <dd>{new Date(ar.expiresAt).toLocaleString()}</dd>
                </>
              )}
            </>
          )}
        </dl>

        {ar.status === "pending" && (
          <Can action="decide">
            <section className="space-y-6 pt-4 border-t" style={{ borderColor: "var(--border)" }}>
              <div className="space-y-3">
                <h2 className="text-lg font-semibold">Approve</h2>
                <FormWrapper action={approveRequest} className="space-y-3">
                  <FormField type="hidden" name="id" defaultValue={ar.id} />
                  <FormField
                    type="text"
                    name="expiresAt"
                    label="Expires at (ISO 8601, max 30 days)"
                    required
                    defaultValue={defaultExpiresAt()}
                  />
                  <FormField
                    type="textarea"
                    name="reason"
                    label="Reason (optional)"
                    inputProps={{ rows: 2 }}
                  />
                  <button
                    type="submit"
                    className="px-3 py-1.5 text-sm border rounded"
                    style={{ borderColor: "var(--border)", background: "#86efac33" }}
                  >
                    Approve
                  </button>
                </FormWrapper>
              </div>

              <div className="space-y-3">
                <h2 className="text-lg font-semibold">Deny</h2>
                <FormWrapper action={denyRequest} className="space-y-3">
                  <FormField type="hidden" name="id" defaultValue={ar.id} />
                  <FormField
                    type="textarea"
                    name="reason"
                    label="Reason"
                    required
                    inputProps={{ rows: 3 }}
                  />
                  <button
                    type="submit"
                    className="px-3 py-1.5 text-sm border rounded"
                    style={{ borderColor: "var(--border)", background: "#fca5a533" }}
                  >
                    Deny
                  </button>
                </FormWrapper>
              </div>
            </section>
          </Can>
        )}
      </div>
    </PermissionsProvider>
  );
}

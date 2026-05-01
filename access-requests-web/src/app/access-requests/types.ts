/** Mirrors the API's access_requests table shape. */
export interface AccessRequest {
  id: string;
  requesterId: string;
  purpose: string;
  scope: string;
  justification: string;
  status: "pending" | "approved" | "denied";
  approverId?: string | null;
  decidedAt?: string | null;
  decisionReason?: string | null;
  expiresAt?: string | null;
  createdAt: string;
  updatedAt: string;
}

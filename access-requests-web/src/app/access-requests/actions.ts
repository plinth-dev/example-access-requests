"use server";

import { createAction } from "@plinth-dev/forms/server";
import { z } from "zod";

import { accessRequestsApi } from "@/lib/api-client";

import type { AccessRequest } from "./types";

const createSchema = z.object({
  purpose: z.string().min(1).max(200),
  scope: z.string().min(1).max(200),
  justification: z.string().min(1).max(2000),
});

/** Create a new access request. Used by /access-requests/new. */
export const createRequest = createAction({
  schema: createSchema,
  execute: async (input) => {
    const r = await accessRequestsApi().post<AccessRequest>("/access-requests", input);
    if (!r.success || !r.data) {
      throw new Error(r.error?.message ?? "create failed");
    }
    return r.data;
  },
  revalidate: "/access-requests",
  successMessage: () => "Request submitted.",
  redirectTo: (data) => `/access-requests/${data.id}`,
});

const approveSchema = z.object({
  id: z.string().min(1),
  expiresAt: z
    .string()
    .min(1)
    .transform((s) => new Date(s).toISOString()),
  reason: z.string().max(1000).optional(),
});

/** Approve a pending request. Used by the detail page's Approve form. */
export const approveRequest = createAction({
  schema: approveSchema,
  execute: async ({ id, expiresAt, reason }) => {
    const r = await accessRequestsApi().post<AccessRequest>(
      `/access-requests/${encodeURIComponent(id)}/approve`,
      { expiresAt, reason: reason || undefined },
    );
    if (!r.success || !r.data) {
      throw new Error(r.error?.message ?? "approve failed");
    }
    return r.data;
  },
  revalidate: "/access-requests",
  successMessage: () => "Approved.",
  redirectTo: (data) => `/access-requests/${data.id}`,
});

const denySchema = z.object({
  id: z.string().min(1),
  reason: z.string().min(1).max(1000),
});

/** Deny a pending request. Used by the detail page's Deny form. */
export const denyRequest = createAction({
  schema: denySchema,
  execute: async ({ id, reason }) => {
    const r = await accessRequestsApi().post<AccessRequest>(
      `/access-requests/${encodeURIComponent(id)}/deny`,
      { reason },
    );
    if (!r.success || !r.data) {
      throw new Error(r.error?.message ?? "deny failed");
    }
    return r.data;
  },
  revalidate: "/access-requests",
  successMessage: () => "Denied.",
  redirectTo: (data) => `/access-requests/${data.id}`,
});

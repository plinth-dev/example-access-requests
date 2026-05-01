import { ServerTable } from "@plinth-dev/tables";
import { parseTableSearchParams } from "@plinth-dev/tables/server";
import Link from "next/link";

import { accessRequestsApi } from "@/lib/api-client";
import { requireAuth } from "@/lib/auth";

import { columns } from "./columns";
import type { AccessRequest } from "./types";

interface PaginatedRequests {
  items: AccessRequest[];
  meta: {
    page: number;
    pageSize: number;
    totalCount?: number;
    totalPages?: number;
    nextCursor?: string;
    hasNext: boolean;
  };
}

export default async function AccessRequestsPage({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  await requireAuth();
  const sp = await searchParams;
  const params = parseTableSearchParams(sp, [
    "purpose",
    "scope",
    "status",
    "created_at",
    "updated_at",
    "decided_at",
  ]);

  const qs = new URLSearchParams();
  qs.set("page", String(params.page));
  qs.set("pageSize", String(params.pageSize));
  if (params.sortBy) qs.set("sortBy", params.sortBy);
  if (params.sortOrder) qs.set("sortOrder", params.sortOrder);
  if (params.search) qs.set("q", params.search);
  for (const [key, value] of Object.entries(params.filters)) {
    qs.set(key, Array.isArray(value) ? value.join(",") : value);
  }

  const r = await accessRequestsApi().get<PaginatedRequests>(`/access-requests?${qs.toString()}`);
  if (!r.success || !r.data) {
    return (
      <div className="space-y-3">
        <h1 className="text-2xl font-semibold">Access requests</h1>
        <p className="text-sm" style={{ color: "var(--muted)" }}>
          Failed to load: {r.error?.message ?? "unknown error"}
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Access requests</h1>
        <Link
          href="/access-requests/new"
          className="px-3 py-1.5 text-sm border rounded"
          style={{ borderColor: "var(--border)" }}
        >
          New request
        </Link>
      </header>

      <ServerTable
        columns={columns}
        data={r.data.items}
        pagination={r.data.meta}
        searchPlaceholder="Search purpose or scope..."
        filters={[
          {
            type: "select",
            key: "status",
            label: "Status",
            options: [
              { value: "pending", label: "Pending" },
              { value: "approved", label: "Approved" },
              { value: "denied", label: "Denied" },
            ],
          },
        ]}
        emptyState={
          <span style={{ color: "var(--muted)" }}>
            No requests yet —{" "}
            <Link href="/access-requests/new" className="underline">
              file one
            </Link>
            .
          </span>
        }
      />
    </div>
  );
}

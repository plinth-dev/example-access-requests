"use client";

import type { ColumnDef } from "@plinth-dev/tables";
import Link from "next/link";

import type { AccessRequest } from "./types";

const STATUS_BG: Record<AccessRequest["status"], string> = {
  pending: "#fde68a55",
  approved: "#86efac55",
  denied: "#fca5a555",
};

export const columns: ColumnDef<AccessRequest>[] = [
  {
    id: "purpose",
    accessorKey: "purpose",
    header: "Purpose",
    cell: ({ row }) => (
      <Link href={`/access-requests/${row.original.id}`} className="underline">
        {row.original.purpose}
      </Link>
    ),
  },
  {
    id: "scope",
    accessorKey: "scope",
    header: "Scope",
  },
  {
    id: "requester",
    accessorKey: "requesterId",
    header: "Requester",
    cell: ({ row }) => <code className="text-xs">{row.original.requesterId}</code>,
  },
  {
    id: "status",
    accessorKey: "status",
    header: "Status",
    cell: ({ row }) => (
      <span
        className="px-2 py-0.5 rounded text-xs"
        style={{ background: STATUS_BG[row.original.status] }}
      >
        {row.original.status}
      </span>
    ),
  },
  {
    id: "created_at",
    accessorKey: "createdAt",
    header: "Created",
    cell: ({ row }) => new Date(row.original.createdAt).toLocaleDateString(),
  },
];

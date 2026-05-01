import Link from "next/link";

import { getCurrentUser } from "@/lib/auth";

export default async function Home() {
  const user = await getCurrentUser();
  // Dev-only impersonation shortcuts — never rendered in production.
  const showDevShortcuts = process.env.NODE_ENV !== "production";
  return (
    <div className="space-y-6 max-w-2xl">
      <header className="space-y-2">
        <h1 className="text-3xl font-semibold">Plinth example — Access requests</h1>
        <p className="text-sm" style={{ color: "var(--muted)" }}>
          A working internal-tool for "engineer requests temporary production access; an approver
          decides; audit log captures everything." Exercises every Plinth SDK at once: api-client,
          authz, audit, otel, forms, tables.
        </p>
      </header>

      <section className="space-y-3">
        <h2 className="text-xl font-semibold">You are…</h2>
        {user ? (
          <p>
            Signed in as <strong>{user.id}</strong> with roles{" "}
            <code>{user.roles.join(", ") || "(none)"}</code>.
          </p>
        ) : (
          <p>
            Not signed in. Use a dev shortcut below or set the cookie directly:{" "}
            <code>plinth_dev_user=alice:requester</code>.
          </p>
        )}
      </section>

      <section className="space-y-3">
        <h2 className="text-xl font-semibold">Try it</h2>
        <ul className="space-y-2 list-disc pl-5">
          {showDevShortcuts && (
            <>
              <li>
                <Link href="/sign-in?as=alice:requester" className="underline">
                  Sign in as alice (requester)
                </Link>
                {" — can file requests, see her own"}
              </li>
              <li>
                <Link href="/sign-in?as=bob:approver" className="underline">
                  Sign in as bob (approver)
                </Link>
                {" — can see all, approve/deny"}
              </li>
              <li>
                <Link href="/sign-in?as=charlie:admin" className="underline">
                  Sign in as charlie (admin)
                </Link>
                {" — same as approver"}
              </li>
              <li>
                <Link href="/sign-out" className="underline">
                  Sign out
                </Link>
              </li>
            </>
          )}
          <li>
            <Link href="/access-requests" className="underline">
              All requests
            </Link>
          </li>
          <li>
            <Link href="/access-requests/new" className="underline">
              File a new request
            </Link>
          </li>
        </ul>
      </section>

      <section className="space-y-2 text-sm" style={{ color: "var(--muted)" }}>
        <p>
          Source on{" "}
          <a href="https://github.com/plinth-dev/example-access-requests" className="underline">
            github.com/plinth-dev/example-access-requests
          </a>
          . Architecture and SDK references at{" "}
          <a href="https://plinth.run" className="underline">
            plinth.run
          </a>
          .
        </p>
      </section>
    </div>
  );
}

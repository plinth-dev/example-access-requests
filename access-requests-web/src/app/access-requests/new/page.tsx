import { FormField, FormWrapper } from "@plinth-dev/forms/client";

import { requireAuth } from "@/lib/auth";

import { createRequest } from "../actions";

export default async function NewRequest() {
  await requireAuth();
  return (
    <div className="space-y-4 max-w-xl">
      <header>
        <h1 className="text-2xl font-semibold">New access request</h1>
        <p className="text-sm mt-1" style={{ color: "var(--muted)" }}>
          File a request for temporary production access. An approver will review and decide.
        </p>
      </header>

      <FormWrapper action={createRequest} className="space-y-3">
        <FormField
          type="text"
          name="purpose"
          label="Purpose"
          required
          inputProps={{ placeholder: "Investigate incident #1234" }}
        />
        <FormField
          type="text"
          name="scope"
          label="Scope"
          required
          inputProps={{ placeholder: "AWS prod read-only" }}
        />
        <FormField
          type="textarea"
          name="justification"
          label="Justification"
          required
          inputProps={{
            rows: 5,
            placeholder: "What you'll do, why now, who's already aware...",
          }}
        />
        <button
          type="submit"
          className="px-3 py-1.5 text-sm border rounded"
          style={{ borderColor: "var(--border)" }}
        >
          Submit
        </button>
      </FormWrapper>
    </div>
  );
}

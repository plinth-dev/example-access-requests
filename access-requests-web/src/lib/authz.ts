import "server-only";

import { getClient } from "@plinth-dev/authz";
import type { User } from "./auth";
import { env } from "./env";

// First call reads CERBOS_ADDRESS / CERBOS_TLS / NODE_ENV; cached
// afterwards. authz.getClient() picks these up from process.env, so
// the env import here is just for the side-effect of validation +
// guaranteeing the values are set before this module loads.
void env;

/**
 * Convenience wrapper around `getClient().permissionMap(...)` for the
 * AccessRequest resource. Routes that render a request view should call
 * this in their layout, then pass the result to `<PermissionsProvider>`.
 */
export async function accessRequestPermissionMap(
  user: User,
  requestId: string,
  actions: readonly string[] = ["read", "decide"],
) {
  return getClient().permissionMap(
    {
      id: user.id,
      roles: [...user.roles],
      auxData: { jwt: user.token },
    },
    { kind: "AccessRequest", id: requestId },
    [...actions],
  );
}

// Answered by the running server, not prerendered by the build.
export const dynamic = "force-dynamic";

/**
 * Tells the probes of the container that the server handles requests. It does
 * not check Keycloak or the API: their failure must not take the site down.
 */
export function GET() {
  return Response.json({ status: "ok" });
}

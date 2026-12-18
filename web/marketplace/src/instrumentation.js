/**
 * Runs once when the Next.js server starts. The startup work is Node.js only,
 * so it lives in a module that the Edge runtime never loads.
 */
export async function register() {
  if (process.env.NEXT_RUNTIME === "nodejs") {
    await import("./instrumentation-node");
  }
}

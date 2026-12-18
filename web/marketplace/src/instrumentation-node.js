// Startup checks of the Node.js server, loaded by src/instrumentation.js.
// An invalid configuration stops the server before it serves a request, with
// a message that names every missing or invalid variable.
import { getEnv } from "@/config/env";

try {
  getEnv();
} catch (error) {
  console.error(error instanceof Error ? error.message : error);
  process.exit(1);
}

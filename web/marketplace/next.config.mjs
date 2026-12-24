import { fileURLToPath } from "node:url";

// Baseline security headers for every response. A Content-Security-Policy
// needs nonces for the inline scripts of Next.js and is not set yet.
const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "X-Frame-Options", value: "DENY" },
  {
    key: "Permissions-Policy",
    value: "camera=(), microphone=(), geolocation=(), payment=()",
  },
];

/** @type {import("next").NextConfig} */
const nextConfig = {
  poweredByHeader: false,
  // The container image runs the standalone server, which comes with only the
  // files it needs (deploy/docker/marketplace.Dockerfile). They are traced
  // from the root of the workspace, which holds the installed dependencies.
  output: "standalone",
  outputFileTracingRoot: fileURLToPath(new URL("..", import.meta.url)),
  // The dev server is reached through Envoy at merch.localhost; without this,
  // next dev blocks its dev resources and HMR for that origin.
  allowedDevOrigins: ["merch.localhost"],
  // next dev would otherwise write and restore an AGENTS.md with instructions
  // for coding agents; ours live in .claude/rules/web.md.
  agentRules: false,
  experimental: { agentUpgrade: false },
  // The UI package ships its JSX sources; Next.js bundles and compiles them.
  transpilePackages: ["@merch-store/ui"],
  // Tailwind CSS v4 runs as a Turbopack loader on every stylesheet; the
  // styles and theme live in @merch-store/ui (globals.css).
  turbopack: {
    rules: {
      "*.css": { loaders: ["@tailwindcss/turbopack"] },
    },
  },
  async headers() {
    return [{ source: "/:path*", headers: securityHeaders }];
  },
};

export default nextConfig;

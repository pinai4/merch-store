import { Button } from "@merch-store/ui/components/button";

import { LOGIN_PATH } from "@/auth/paths";

export const metadata = { title: "Login failed – Merch Store" };

/** Shown when a login could not be started or completed. */
export default function LoginErrorPage() {
  return (
    <main className="flex flex-col items-start gap-6">
      <h1 className="text-3xl font-bold tracking-tight">Login failed</h1>
      <p>We could not log you in. Please try again.</p>
      <Button asChild>
        <a href={LOGIN_PATH}>Log in again</a>
      </Button>
    </main>
  );
}

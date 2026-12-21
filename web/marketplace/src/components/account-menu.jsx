import { Button } from "@merch-store/ui/components/button";

import { LOGIN_PATH, LOGOUT_PATH } from "@/auth/paths";

/**
 * Account area of the header: the login link for a guest, the name and the
 * logout button for a logged-in user.
 *
 * @param {{ userName?: string }} props `userName` is missing for a guest.
 */
export function AccountMenu({ userName }) {
  if (userName === undefined) {
    return (
      <Button asChild size="sm">
        <a href={LOGIN_PATH}>Log in</a>
      </Button>
    );
  }
  return (
    <>
      <span className="max-w-48 truncate text-sm">{userName}</span>
      <form action={LOGOUT_PATH} method="post">
        <Button type="submit" variant="outline" size="sm">
          Log out
        </Button>
      </form>
    </>
  );
}

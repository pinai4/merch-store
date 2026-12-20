import Link from "next/link";

/**
 * Header of every marketplace page: the store name, linking to the home page,
 * and the account area on the right.
 *
 * @param {{ account?: import("react").ReactNode }} props `account` is the
 *   account area: the login button or the user's name.
 */
export function SiteHeader({ account }) {
  return (
    <header className="border-b">
      <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-4 px-4">
        <Link href="/" className="text-lg font-semibold tracking-tight">
          Merch Store
        </Link>
        {account ? (
          <div className="flex items-center gap-2">{account}</div>
        ) : null}
      </div>
    </header>
  );
}

import "@merch-store/ui/globals.css";

import { getSession } from "@/auth/session";
import { AccountMenu } from "@/components/account-menu";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";

export const metadata = {
  title: "Merch Store",
  description: "Merchandise shop",
};

/**
 * Root layout of the marketplace: header, page content and footer. It reads
 * the session cookie for the header, so every page renders per request.
 *
 * @param {{ children: import("react").ReactNode }} props
 */
export default async function RootLayout({ children }) {
  const session = await getSession();

  return (
    <html lang="en">
      <body className="flex min-h-screen flex-col antialiased">
        <SiteHeader account={<AccountMenu userName={session?.user.name} />} />
        <div className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
          {children}
        </div>
        <SiteFooter />
      </body>
    </html>
  );
}

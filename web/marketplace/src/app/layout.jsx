import "@merch-store/ui/globals.css";

import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";

export const metadata = {
  title: "Merch Store",
  description: "Merchandise shop",
};

/**
 * Root layout of the marketplace: header, page content and footer.
 *
 * @param {{ children: import("react").ReactNode }} props
 */
export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body className="flex min-h-screen flex-col antialiased">
        <SiteHeader />
        <div className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">
          {children}
        </div>
        <SiteFooter />
      </body>
    </html>
  );
}

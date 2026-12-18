export const metadata = {
  title: "Merch Store",
  description: "Merchandise shop",
};

/**
 * Root layout of the marketplace.
 *
 * @param {{ children: import("react").ReactNode }} props
 */
export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}

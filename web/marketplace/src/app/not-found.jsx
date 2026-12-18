import Link from "next/link";

/** Shown for an unknown path or when a page calls notFound(). */
export default function NotFound() {
  return (
    <main>
      <h1>Page not found</h1>
      <p>
        <Link href="/">Go to the home page</Link>
      </p>
    </main>
  );
}

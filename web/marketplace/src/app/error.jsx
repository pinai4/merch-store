"use client";

/**
 * Shown when rendering a page fails. The error details stay in the server
 * log; the page shows only a generic message. `retry` requests the data again
 * and renders the page.
 *
 * @param {{ retry: () => void }} props
 */
export default function Error({ retry }) {
  return (
    <main>
      <h1>Something went wrong</h1>
      <button type="button" onClick={() => retry()}>
        Try again
      </button>
    </main>
  );
}

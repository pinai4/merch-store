"use client";

/**
 * Shown when rendering a page fails. The error details stay in the server
 * log; the page shows only a generic message.
 *
 * @param {{ reset: () => void }} props
 */
export default function Error({ reset }) {
  return (
    <main>
      <h1>Something went wrong</h1>
      <button type="button" onClick={() => reset()}>
        Try again
      </button>
    </main>
  );
}

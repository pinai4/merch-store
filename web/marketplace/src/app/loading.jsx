/** Shown while a page of the segment renders on the server. */
export default function Loading() {
  return (
    <p role="status" aria-live="polite">
      Loading…
    </p>
  );
}

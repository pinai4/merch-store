/**
 * Reads the page token of the listing from the `pageToken` search parameter.
 * An empty one is the first page; of a repeated parameter the first value
 * counts.
 *
 * @param {string | string[] | undefined} value
 * @returns {string | undefined} `undefined` for the first page.
 */
export function parsePageToken(value) {
  return (Array.isArray(value) ? value[0] : value) || undefined;
}

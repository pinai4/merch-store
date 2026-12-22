/** The API reads the page number as an `int32` and rejects a larger one. */
const MAX_PAGE_NUMBER = 2 ** 31 - 1;

/**
 * Reads the page number of the listing from the `page` search parameter. A
 * value that is not a positive whole number is the first page; of a repeated
 * parameter the first value counts. A number too large for the API becomes the
 * largest one it accepts, which is after the last page as well.
 *
 * @param {string | string[] | undefined} value
 * @returns {number}
 */
export function parsePageNumber(value) {
  const text = (Array.isArray(value) ? value[0] : value) ?? "";
  const number = /^\d+$/.test(text) ? Number(text) : 1;
  return Math.min(Math.max(number, 1), MAX_PAGE_NUMBER);
}

/**
 * Path of the home page that shows the page of products with the number.
 *
 * @param {number} pageNumber
 * @returns {string}
 */
export function pageHref(pageNumber) {
  return pageNumber === 1 ? "/" : `/?page=${pageNumber}`;
}

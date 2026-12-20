/**
 * Converts an `int64` or `uint64` value of the API to a number. The proto3
 * JSON mapping sends these values as strings, and omits a field that holds
 * the default value, so `undefined` is `0`.
 *
 * Use it only for values known to fit a safe integer, such as prices in
 * cents; use `BigInt()` for the others.
 *
 * @param {string | undefined} value Value of the field, for example `"1999"`.
 * @returns {number}
 * @throws {RangeError} When the value is not an integer or is not a safe integer.
 */
export function int64ToNumber(value) {
  if (value === undefined) {
    return 0;
  }
  const number = /^-?\d+$/.test(value) ? Number(value) : NaN;
  if (!Number.isSafeInteger(number)) {
    throw new RangeError(`Not a safe integer: ${JSON.stringify(value)}`);
  }
  return number;
}

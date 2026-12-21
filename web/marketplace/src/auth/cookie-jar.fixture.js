/**
 * In-memory replacement of the cookie store of next/headers for tests. It
 * keeps the attributes of every cookie that was set.
 */
export function createCookieJar() {
  /** @type {Map<string, { value: string, options: Record<string, unknown> }>} */
  const jar = new Map();
  return {
    jar,
    /** @param {string} name */
    get: (name) => jar.get(name),
    /**
     * @param {string} name
     * @param {string} value
     * @param {Record<string, unknown>} [options]
     */
    set: (name, value, options = {}) => {
      jar.set(name, { value, options });
    },
    /** @param {string | { name: string }} cookie */
    delete: (cookie) => {
      jar.delete(typeof cookie === "string" ? cookie : cookie.name);
    },
  };
}

// @vitest-environment node
import { base64url, EncryptJWT } from "jose";
import { beforeEach, describe, expect, it } from "vitest";

import { createCookieJar } from "./cookie-jar.fixture";
import { encrypt } from "./encrypted-cookie";
import { clearSession, readSession, writeSession } from "./session-store";

let store = createCookieJar();

beforeEach(() => {
  store = createCookieJar();
});

const now = () => Math.floor(Date.now() / 1000);

/** @param {Partial<import("./session-store").Session>} [overrides] */
const session = (overrides) => ({
  accessToken: "access",
  refreshToken: "refresh",
  idToken: "id",
  accessTokenExpiresAt: now() + 300,
  refreshTokenExpiresAt: now() + 1800,
  user: { sub: "user-1", name: "Dev Customer" },
  ...overrides,
});

/**
 * A string as long as a JWT with the claims and a signature of the given size.
 *
 * @param {Record<string, unknown>} claims
 * @param {number} signatureBytes
 */
function tokenLike(claims, signatureBytes) {
  const header = { alg: "RS256", typ: "JWT", kid: "k".repeat(43) };
  return [
    base64url.encode(JSON.stringify(header)),
    base64url.encode(JSON.stringify(claims)),
    base64url.encode(new Uint8Array(signatureBytes)),
  ].join(".");
}

/** Tokens with the claims Keycloak issues for the admin user of the realm. */
function realisticSession() {
  const id = "3d24cd18-ac45-42c5-800f-47083d2c9a5e";
  const common = {
    exp: 1797854956,
    iat: 1797854656,
    auth_time: 1797854656,
    jti: `onrtac:${id}`,
    iss: "http://auth.merch.localhost:8080/realms/merch",
    sub: id,
    azp: "marketplace",
    sid: "RxQ18n8uCI1qLAmjXy0y1VHI",
  };
  const profile = {
    email_verified: true,
    name: "Dev Admin",
    preferred_username: "admin",
    given_name: "Dev",
    family_name: "Admin",
    email: "admin@merch.localhost",
  };
  return session({
    accessToken: tokenLike(
      {
        ...common,
        ...profile,
        typ: "Bearer",
        aud: ["merch-api", "account"],
        acr: "1",
        "allowed-origins": ["http://merch.localhost:8080"],
        realm_access: {
          roles: [
            "offline_access",
            "admin",
            "uma_authorization",
            "default-roles-merch",
            "customer",
          ],
        },
        resource_access: {
          account: {
            roles: ["manage-account", "manage-account-links", "view-profile"],
          },
        },
        scope: "openid email profile",
      },
      256,
    ),
    refreshToken: tokenLike(
      {
        ...common,
        typ: "Refresh",
        aud: common.iss,
        scope: "openid web-origins acr merch-api roles profile basic email",
      },
      64,
    ),
    idToken: tokenLike(
      {
        ...common,
        ...profile,
        typ: "ID",
        aud: "marketplace",
        nonce: "n".repeat(43),
        at_hash: "a".repeat(22),
        acr: "1",
      },
      256,
    ),
  });
}

/** A token of `length` characters. */
const long = (/** @type {number} */ length) => "x".repeat(length);

describe("session store", () => {
  it("returns the session it wrote, from one cookie when it fits", async () => {
    const written = session();
    await writeSession(written, store);

    expect([...store.jar.keys()]).toEqual(["merch_session.0"]);
    expect(await readSession(store)).toEqual(written);
  });

  it("sets httpOnly, SameSite=Lax cookies that end with the refresh token", async () => {
    const written = session();
    await writeSession(written, store);

    expect(store.jar.get("merch_session.0")?.options).toEqual({
      httpOnly: true,
      sameSite: "lax",
      secure: false,
      expires: new Date(written.refreshTokenExpiresAt * 1000),
    });
  });

  it("does not store a readable token", async () => {
    await writeSession(session({ accessToken: "secret-access-token" }), store);

    const value = store.jar.get("merch_session.0")?.value ?? "";
    const decoded = value
      .split(".")
      .map((part) => Buffer.from(part, "base64url").toString("latin1"))
      .join();
    expect(decoded).not.toContain("secret-access-token");
  });

  it("keeps every cookie under 4 KB, at most three, with realistic Keycloak tokens", async () => {
    const written = realisticSession();
    await writeSession(written, store);

    expect(store.jar.size).toBeGreaterThan(1);
    expect(store.jar.size).toBeLessThanOrEqual(3);
    for (const [name, { value, options }] of store.jar) {
      const expires = /** @type {Date} */ (options.expires).toUTCString();
      const header = `${name}=${value}; Path=/; Expires=${expires}; Secure; HttpOnly; SameSite=lax`;
      expect(header.length).toBeLessThan(4096);
    }
    expect(await readSession(store)).toEqual(written);
  });

  it("removes the cookies left over from a longer session", async () => {
    await writeSession(session({ accessToken: long(6000) }), store);
    expect(store.jar.size).toBe(3);

    const shorter = session();
    await writeSession(shorter, store);

    expect([...store.jar.keys()]).toEqual(["merch_session.0"]);
    expect(await readSession(store)).toEqual(shorter);
  });

  it("refuses a session over the limit and writes nothing", async () => {
    await expect(
      writeSession(session({ accessToken: long(12000) }), store),
    ).rejects.toThrow("more than the limit of 3");
    expect(store.jar.size).toBe(0);
  });

  it("removes every cookie of the session", async () => {
    await writeSession(session({ accessToken: long(6000) }), store);
    await clearSession(store);

    expect(store.jar.size).toBe(0);
    expect(await readSession(store)).toBeUndefined();
  });
});

describe("readSession treats as no session", () => {
  it("no cookie", async () => {
    expect(await readSession(store)).toBeUndefined();
  });

  it.each(["garbage", "a.b.c.d.e"])("the value %j", async (value) => {
    store.set("merch_session.0", value);
    expect(await readSession(store)).toBeUndefined();
  });

  it("a changed cookie", async () => {
    await writeSession(session(), store);
    const value = store.jar.get("merch_session.0")?.value ?? "";
    // A character of the ciphertext, not the last one, whose low bits are unused.
    const at = value.length - 40;
    const changed = value[at] === "A" ? "B" : "A";
    store.set(
      "merch_session.0",
      value.slice(0, at) + changed + value.slice(at + 1),
    );
    expect(await readSession(store)).toBeUndefined();
  });

  it.each(["merch_session.0", "merch_session.1", "merch_session.2"])(
    "a session without its part %s",
    async (name) => {
      await writeSession(session({ accessToken: long(6000) }), store);
      store.delete(name);
      expect(await readSession(store)).toBeUndefined();
    },
  );

  it("parts of two sessions", async () => {
    await writeSession(session({ accessToken: long(6000) }), store);
    const foreign = store.jar.get("merch_session.1")?.value ?? "";
    await writeSession(session({ accessToken: long(6000) }), store);
    store.set("merch_session.1", foreign);
    expect(await readSession(store)).toBeUndefined();
  });

  it("a cookie encrypted with another key", async () => {
    const value = await new EncryptJWT({ data: session() })
      .setProtectedHeader({ alg: "dir", enc: "A256GCM" })
      .setAudience("session")
      .setExpirationTime("1h")
      .encrypt(new Uint8Array(32));
    store.set("merch_session.0", value);
    expect(await readSession(store)).toBeUndefined();
  });

  it("an expired session", async () => {
    await writeSession(session({ refreshTokenExpiresAt: now() - 1 }), store);
    expect(await readSession(store)).toBeUndefined();
  });

  it("a cookie made for another purpose", async () => {
    store.set(
      "merch_session.0",
      await encrypt(session(), "login", now() + 600),
    );
    expect(await readSession(store)).toBeUndefined();
  });

  it("a session of another shape", async () => {
    store.set(
      "merch_session.0",
      await encrypt({ user: "someone" }, "session", now() + 600),
    );
    expect(await readSession(store)).toBeUndefined();
  });
});

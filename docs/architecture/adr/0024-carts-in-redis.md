# 0024. Carts in Redis

Status: accepted.

## Context

`cart` uses only Redis (ADR [0005](0005-database-per-service.md)). Redis is often run as a cache, where losing data is harmless; a lost cart is not. It has to be decided how Redis is run, how a cart is stored and changed, how long it lives, and how services share one Redis without reaching each other's data.

A cart has rules that cover the whole cart: the number of different SKUs, the units of each, and the merge of two carts (ADR [0023](0023-guest-and-user-carts.md)). Requests that change one cart can arrive at the same time, for example from two tabs.

## Decision

- **System of record.** Redis is the only store of carts, not a cache in front of another one. It writes every change to an append-only file (AOF) on a persistent volume, flushed to disk once per second (`appendfsync everysec`), and never evicts keys (`maxmemory-policy noeviction`).
- **One value per cart.** The cart is an aggregate (ADR [0014](0014-go-service-template.md)), stored as one serialized value under one key: `cart:user:<sub>` or `cart:guest:<id>`. A command loads the cart, the domain changes it, and the repository saves it as a whole.
- **Version check.** A save succeeds only if the cart has not changed since it was loaded, checked with `WATCH` and `MULTI`; otherwise it reports a conflict, and no update is lost. The merge watches both carts, and saves one and deletes the other in one transaction.
- **Expiry.** A guest cart expires 30 days after its last change; reading does not extend it. A user's cart does not expire. A missing or expired cart is an empty cart.
- **One Redis per environment.** Every service that uses Redis has a Redis user of its own, which can access only the keys with the prefix of the service: `cart` only `cart:*`. This is the counterpart of a database and a database user per service in ADR 0005.

## Alternatives

- **A Redis hash with a field per SKU, changed with `HINCRBY`.** Adding a quantity is one atomic command without a conflict. But the limits need a check together with the change, which leads to Lua scripts: the rules of the cart would then live in the adapter, in a second language, out of reach of the unit tests of the domain. A hash also does not keep the order in which items were added.
- **PostgreSQL for all carts.** No confirmed change is lost, the carts of users take disk space instead of memory, and the merge is still one transaction. But a cart is read and written by one key and needs no joins, guest carts need a cleanup job, which Redis replaces with an expiry, and losing the last second of changes is acceptable for a cart. This is the way to go if carts need stronger durability: the store is behind the port of the repository.
- **PostgreSQL for the carts of users, Redis for those of guests.** Each kind of cart gets the store that fits its lifetime. But the merge then spans two stores without a common transaction: after a crash between saving the user's cart and deleting the guest cart, a repeated merge would add the quantities again, unless PostgreSQL also records which guest carts are merged. The service would also have two repositories for one aggregate and depend on two stores.
- **Redis as a cache in front of PostgreSQL.** Two copies to keep consistent, for a load that either store handles alone.
- **A lock per cart.** Commands on one cart would wait for each other instead of repeating, but a lock needs a timeout and a rule for an owner that dies while holding it. Conflicts on one cart are rare.
- **A Redis per service.** Full isolation of memory and settings, but one more stateful component to run for each service that needs a few keys.
- **`appendfsync always`.** No confirmed change is lost, but every write waits for the disk.

## Consequences

- A crash of Redis can lose about the last second of changes. This is acceptable for a cart; it would not be for orders or payments, which stay in PostgreSQL.
- When the memory is full, writes fail instead of carts disappearing. The keys of a cache in the same Redis, such as the one of `catalog`, therefore need an expiry. If a cache needs eviction, it gets a Redis of its own.
- The carts of users only grow in number, because they do not expire.
- A change of one item rewrites the whole cart. The limits of ADR 0023 keep the value small.
- A command that meets a conflict has to be repeated from loading the cart.
- The stored format outlives a deployment: a new version of `cart` has to read the carts written by the previous one.
- The transaction of the merge covers two keys, so it works on a single Redis; in Redis Cluster the keys could be on different nodes.

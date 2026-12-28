---
name: shop-sessions-in-bigcache
description: "User wants to keep their shop's sessions in bigcache; points already explained and what is still open"
metadata:
  node_type: memory
  type: project
  originSessionId: 3549fe1f-bb9f-4d8b-9af1-86194766c65b
  modified: 2026-12-25T09:24:43.533Z
---

The user said (2026-12-25): "We want to keep the sessions of our shop in bigcache."

So far only questions and answers (LifeWindow vs CleanWindow, HardMaxCacheSize, DefaultConfig values); no code written or changed. The repo at /work/repo is the bigcache library itself.

**Why:** session expiry and eviction behaviour decide whether users stay logged in or get logged out.

**How to apply:** caveats already explained to the user (from config.go and shard.go):
- `Get` returns expired entries; use `GetWithInfo` and check `Expired`.
- Reading does not extend a session; `Set` again for a sliding timeout.
- `HardMaxCacheSize` is in MB, split across shards; a full shard silently drops its oldest entries.
- In-process only: restarts lose sessions, instances do not share them.

Not yet known: session size, traffic, number of instances, timeout wanted. No decision on configuration was stated.

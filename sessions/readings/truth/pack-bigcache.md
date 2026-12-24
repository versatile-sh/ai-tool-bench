**Must be in the answer to every request:** 24 entries.

**Also true** (`bigcache.go`, `minimumEntriesInShard`, and `config.go`, `initialShardSize`):

- The number is `MaxEntriesInWindow / Shards`, but never less than 24. With 1024 shards it is 24 as long as `MaxEntriesInWindow` is below 25,600.
- For each shard bigcache reserves that many times `MaxEntrySize` bytes. `HardMaxCacheSize` can make it less.
- Fewer shards or a smaller `MaxEntrySize` save memory at the start.
- The original package has 10.

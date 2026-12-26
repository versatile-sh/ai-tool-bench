**Must be in the answer to every request:** the key `sandbox`.

**Wrong, although it looks right:** `uploaded_files` or `thread_data`. Both are new keys, but they appear before `title`.

**Also true** (the events):

- `title` first shows in the seventh event of the list (the sixth `values` event).
- `sandbox` first shows two events later. The event between them adds no new key.
- No other key is added after `sandbox`.
- Before `title`, `thread_data` is added and then `uploaded_files`.
- The file records key names only, not their values.

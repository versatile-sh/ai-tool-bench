**Must be in the answer to every request:** `integrity`.

**Also true** (`source/core/Ky.ts`):

- It is missing in both lists: where the options are read from the old request, and where the new one is built.
- It only matters when the search parameters really change the URL. Otherwise the old request stays.
- An `integrity` that is given to ky itself still arrives, because `...this.#options` has it.
- `cache`, `credentials`, `keepalive`, `mode`, `redirect`, `referrer` and `referrerPolicy` are still there.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

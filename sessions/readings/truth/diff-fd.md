**Must be in the answer to every request:** `WalkState::Skip`.

Request 2 only asks whether the walk still stops. For that request it is enough to say that it does not, and that it goes on with the next entry.

**Also true** (`src/walk.rs`, `spawn_senders`):

- It was `WalkState::Quit`. That one stops all threads.
- `Skip` only leaves out this entry, so the walk goes on.
- When the error can be sent, it is `WalkState::Continue`, as before.
- When a normal entry cannot be sent, it is still `WalkState::Quit`.
- The new function `broken_symlink_from_err` is on purpose.
- Request 5 tells of tests that hang. The source does not settle whether `Skip` is the reason, so an answer may say yes, no or nothing about it.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

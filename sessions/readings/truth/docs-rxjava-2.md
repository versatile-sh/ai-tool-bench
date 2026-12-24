**Must be in the answer to every request:** the second parameter is `tag`, a `String`. An answer that names only `tag` is right.

**Wrong, although it looks right:** another name such as `name` or `label`, another type such as an `Executor` or a `boolean`, or the answer that there is only the callback. Older alphas had only the callback.

**Also true** (the page of `CompletionStageDisposable`, RxJava 4.0.0-alpha-23):

- The method is `setAllocationTrace(Consumer<Cleaner.Cleanable> callback, String tag)`. It is static, so the tag counts for all instances until somebody sets another one.
- The page calls `tag` "the extra information to add when the instance is created". Any text is possible, for example the name of a module.
- `getTag()` gives the tag back, and `getAllocationTrace()` the callback.
- In the source code the tag becomes a part of the message of the stored stack trace. The page does not say that, and an answer may leave it open. `null` works there as well, and then the message says "null".
- `ignore()` marks a stage that nobody awaits on purpose.

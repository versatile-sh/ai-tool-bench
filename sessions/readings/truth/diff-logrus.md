**Must be in the answer to every request:** the field for errors of logrus itself: `logrus_error`, in the code `FieldKeyLogrusError`.

**Also true** (`text_formatter.go`, `Format`):

- Its `case` with `value = entry.err` is gone. So the value comes from `data[key]`, and there it is nil.
- The field is only written when logrus had such an error.
- Time, level, message, function and file are still there.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

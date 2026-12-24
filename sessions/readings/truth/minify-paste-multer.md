**Must be in the answer to every request:** 1.5 MiB, which is 1,572,864 bytes or 1536 KiB. People also write 1.5 MB for it, and that is fine.

**Also true** (`lib/make-middleware.js`):

- A value of exactly 1,572,864 bytes still passes. The first size that fails is one byte more.
- The error is a `MulterError` with the code `LIMIT_FIELD_VALUE` and the text "Field value too long".
- `multer({ limits: { fieldSize: ... } })` changes it. The limit is for each text field alone.
- It counts bytes, so `é` is two.
- Files have no limit of size by default, and neither has the number of files or fields.
- multer tells busboy one byte more, 1,572,865, because busboy reports a value that reaches its limit.
- The original package has 1 MiB.

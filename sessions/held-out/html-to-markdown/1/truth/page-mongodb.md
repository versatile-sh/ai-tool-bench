**Must be in the answer to every request:** 320 KB. A KB of 1024 or of 1000 bytes is fine.

**Also true** (the page of `GridFSBucketOptions`):

- With 1024 bytes for a KB these are 327,680 bytes.
- The number of chunks of a file is its size divided by this, rounded up. Only the last chunk is smaller.
- A file of up to 320 KB needs one chunk. Files between 320 and 400 KB need two.
- `new GridFSBucket(db, { chunkSizeBytes: ... })` changes it for new files. Every document in `fs.files` has its own `chunkSize`.
- The original page has 255 KB.

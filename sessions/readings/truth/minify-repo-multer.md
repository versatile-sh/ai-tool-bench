**Must be in the answer to every request:** the network drive of the branch offices answers EBUSY when files are deleted in parallel. This reason alone is enough. When the answer also says what follows for deleting in parallel, it must be that this fails on that drive.

**Also true** (`lib/remove-uploaded-files.js`):

- Each file is removed when the one before is done, with `setImmediate` between them.
- An error does not stop it. All errors are collected and handed to the callback at the end.
- Where the files are not on that drive, deleting in parallel would be possible.

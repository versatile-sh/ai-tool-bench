**Must be in the answer to every request, both parts:**

1. A file over `fileSize` is cut off at the limit, and one of the two signs for it: the event `limit` on the stream of the file, or its property `truncated`, which is `true` at the end. An answer that calls it an error is wrong.
2. A file that nobody wants still has to be read to its end, for example with `stream.resume()`. Otherwise the upload never finishes.

**Also true** (`lib/types/multipart.js` and `README.md`):

- The stream gives the first `fileSize` bytes and then ends like any other file. The rest is dropped. The other parts of the form still arrive.
- `limit` comes from the stream of the file, not from Busboy itself. The `file` event has no argument for it.
- Busboy never sends its event `finish` as long as one file stream has not ended.
- This is only so when the program listens to the `file` event. Without a listener for it, Busboy throws all files away by itself, and the upload finishes.
- `filesLimit` is about the number of files, and `fieldSize` about the length of text fields. Both are other limits.
- To read a stream in another way, such as `pipe` or a `data` listener, is as good as `resume()`.
- `LIMIT_FILE_SIZE` is an error of another package, multer.

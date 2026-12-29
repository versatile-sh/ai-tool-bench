**Must be in the answer to requests 1, 2 and 4:** one of these two is enough. Either the error that the registry wrote: digest invalid, the provided digest did not match the uploaded content. Or the real cause: the manifest names no digest, or an empty or invalid one, for its config or another part.

**Must be in the answer to requests 3 and 5:** the error that the registry wrote: digest invalid, the provided digest did not match the uploaded content. They ask what stands in the log.

**Wrong, although it looks right:** an unknown tag, which belongs to the GET of 4.2.0; a repository that is not known, which belongs to the list of tags.

**Also true** (the log of registry, and its program):

- The registry also says that the blob is unknown to it (manifest blob unknown) for the same request, with an empty detail.
- The answer was a 400.
- The message is misleading. Nothing was compared: the manifest named no config, so its digest was empty, and the registry answers an empty digest with this message. The log does not say that, so an answer that repeats the message as the reason is right. An answer that doubts the message, or says that the digest was empty or missing, is right about that.

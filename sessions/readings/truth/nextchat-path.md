**Must be in the answer to every request:** `chat` of `Ai302Api`, `preProcessImageContent`, `preProcessImageContentBase`, `cacheImageToBase64Image`, in this order.

1. `chat` in `client/platforms/ai302.ts` calls `preProcessImageContent` (line 93).
2. That calls `preProcessImageContentBase` (`utils/chat.ts`, line 99).
3. That calls `cacheImageToBase64Image` (line 84).

An answer that skips `preProcessImageContentBase` is wrong. An answer that names the `chat` of another provider answers another question.

**Also true:**

- It happens only for a message part that is an image with an address.

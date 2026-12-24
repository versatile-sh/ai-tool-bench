**Must be in the answer to every request:** the old proxy of the warehouse cuts longer answers when they are not a Buffer. This reason alone is enough. When the answer also says what follows for a higher number, it must be that answers through this proxy can break.

**Also true** (`lib/response.js`, `res.send`):

- Without an ETag, a text of less than 640 characters goes out as a string. From 640 on it becomes a Buffer first.
- With a higher number, texts between 640 and that number would go out as strings, and the proxy would cut them. A lower number is no danger.
- The branch only runs when no ETag is made. By default Express makes one, and then every text becomes a Buffer.
- The original package has 1000 there.

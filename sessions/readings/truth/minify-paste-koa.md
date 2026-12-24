**Must be in the answer to every request:** 503.

**Also true** (`lib/context.js`, `onerror`):

- A status that is no number, or that is not in the list of known codes, is replaced by 503. 799 is not in that list. A known one, such as 404, stays.
- The body is the text "Service Unavailable", or the message of the error when `err.expose` is true.
- Listeners of `app.on('error')` run before that and still see 799. After that `err.status` is 503 too.
- When a part of the response is already on its way, the status does not change any more.
- The original package sends 500.

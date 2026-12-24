**Must be in the answer to every request:** 307.

**Also true** (`lib/response.js`, `res.redirect`):

- 307 is "Temporary Redirect". A client sends the same method and the same body again to the new address, so a POST stays a POST.
- Another code goes first: `res.redirect(303, '/login')`. After a 303 the client makes a GET.
- The original package sends 302.

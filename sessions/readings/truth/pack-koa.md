**Must be in the answer to every request:** 5.

**Also true** (`lib/application.js` and `lib/request.js`, `ips`):

- They are the last five of the header, so the ones that are nearest to the server. In a longer chain the address of the client itself is missing.
- `ctx.ip` is then the first one of these five.
- `new Koa({ proxy: true, maxIpsCount: 20 })` or `app.maxIpsCount = 20` sets another number.
- With 0 in the options it is 5, too. `app.maxIpsCount = 0` after that switches the limit off.
- The original package has no limit.

**Must be in the answer to every request:** the scanners at the gate hang when they get more than one subdomain. This reason alone is enough. When the answer also says what follows for a change back to 2, it must be that the problem can come back.

**Also true** (`lib/application.js`):

- The remark in the code says that the 3 is there since an outage in March.
- With 3, `shop.eu.example.com` gives only `shop`. With 2 it gives `eu` and `shop`, so more than one.
- `new Koa({ subdomainOffset: 2 })` or `app.subdomainOffset = 2` changes it for one application.
- The original package has 2.

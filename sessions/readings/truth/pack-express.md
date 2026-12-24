**Must be in the answer to every request:** 3.

**Also true** (`lib/application.js`, `defaultConfiguration`, and `lib/request.js`, `subdomains`):

- `shop.eu.example.com` gives `["shop"]`. `a.b.c.example.com` gives `["b", "a"]`.
- For an IP address the list is empty.
- `app.set('subdomain offset', 2)` changes it.
- The original package has 2.

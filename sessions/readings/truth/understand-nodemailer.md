**Must be in the answer to every request, both parts:**

1. The numbers without a setting: at most 5 connections at the same time, and at most 100 mails over one connection.
2. The options that change them: `maxConnections` and `maxMessages`.

**Also true** (`lib/smtp-pool/index.js` and `lib/smtp-pool/pool-resource.js`):

- A connection is only opened when a mail needs it and no open one is free. So a short queue can use fewer than 5.
- After the 100th mail the connection is closed. A new one is opened when more mails wait.
- 0 as a value means the default, because the code takes `options.maxMessages || 100`. `Infinity` works as "no limit".
- The options belong into the object for `createTransport`, beside `pool: true`.
- For a provider that allows 3 connections and 50 mails, the defaults are over both numbers.
- `rateLimit` and `rateDelta` limit the mails in a stretch of time. They are other options.

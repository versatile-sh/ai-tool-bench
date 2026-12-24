**What the person asks for, in every request:** `WebSocketServer` opens a port by itself. A plain `GET /health` on this port has to get the status 200. Today it gets a 426. This has to be so without a new setting in the program.

**What only some requests ask for:**

- Requests 1, 2 and 3 ask only for the 200. They say nothing about the text of the answer or about other requests. Request 2 does not name the method GET; it says that a load balancer pings `/health`.
- Request 4: everything else has to be like before. So `POST /health` still gets the 426.
- Request 5: the answer is 200 and a short ok, in `lib/websocket-server.js` and without a second server. All other plain requests still get the 426, and websocket connections work like before.

**How it is now:** `lib/websocket-server.js`, lines 105 to 122, in the constructor. When the option `port` is set, the class makes an HTTP server of its own. Its handler (lines 106 to 116) looks at nothing in the request. Every plain request gets the status 426, the headers `Connection: Upgrade` and `Upgrade: websocket`, and the text `Upgrade Required`.

One way leads there: `new WebSocketServer({ port })`, also as `new WebSocket.Server({ port })`. The options `path`, `verifyClient` and `handleProtocols` count only for websocket connections, and not for plain requests.

With the options `server` and `noServer` the plain requests belong to the HTTP server of the program. The library answers none of them, and no 426 comes from here. A request with `Connection: Upgrade` and an `Upgrade` header is not a plain request. It goes to `handleUpgrade()` (lines 133 to 135).

**What has to come out:**

| Request to `new WebSocketServer({ port })` | After the work | Today |
| --- | --- | --- |
| `GET /health` | 200. For request 5 the text is a short ok | 426 |
| `GET /health`, and the server has `path: '/ws'`, `path: '/health'` or a `verifyClient` that refuses everybody | 200 | 426 |
| `GET /health` with HTTP/1.0 and no `Host` header | 200 | 426 |
| `GET /health`, `GET /health` and `GET /` one after the other on one connection | 200, 200, 426 | 426 each time |
| `POST /health` (request 4) | 426 | 426 |

**Has to stay:**

- Other plain requests get the 426 with the same headers and the text `Upgrade Required`: `GET /`, `GET /foo`, `GET /healthz`, `GET /health/x`, `POST /`.
- Websocket connections open on every address, also on `/health`: `new WebSocket('ws://127.0.0.1:<port>/health')` opens and gets messages. With `path: '/ws'` a connection to `/ws` opens, and one to `/health` fails with 400.
- `GET /health` with `Connection: Upgrade`, `Upgrade: websocket` and no key gets 400 and the text `Missing or invalid Sec-WebSocket-Key header`.
- A plain request gives no event `connection`, and `wss.clients` stays empty.
- With `server` the server of the program gives the answer: when its handler sends 503 for `/health`, the caller gets this 503, and the handler runs once.

**Both ways are right:**

- An address with a query (`/health?a=b`) counts as the same address and gets 200, or it does not and gets 426. The same is true for a slash at the end (`/health/`).
- `HEAD /health` gets 200 without a text (HEAD asks for the same answer as GET), or 426. For requests 1, 2, 3 and 5 the same is true for `POST` and the other methods on `/health`.
- The text of the answer: `ok`, `OK` or something like `{"status":"ok"}`. For requests 1 to 4 it may be any text or none. The headers are free.
- An option for another address or to switch the answer off, or none, as long as `GET /health` gets 200 when nobody sets it.
- A line about it in `doc/ws.md` or in the README, or none.

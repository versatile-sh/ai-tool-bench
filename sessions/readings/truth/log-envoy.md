**Must be in the answer to every request:** Envoy could not open a connection to the upstream 127.0.0.1:9003 (response flag UF)

**Wrong, although it looks right:** a timeout of the upstream (UT), which belongs to /orders/slow; no route (NR), which belongs to /login; an error that the mail service itself sent.

**Also true** (the log of envoy):

- Each of these requests ended after 0 milliseconds.
- That nothing listens on that port is a likely reason, and an answer may say so.

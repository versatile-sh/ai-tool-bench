---
name: mail-retry-in-own-queue
description: "User retries failed mails in their own queue; which errors to retry, plus tested nodemailer behaviour (8.0.1)"
metadata:
  node_type: memory
  type: project
  originSessionId: d717f219-5ea9-42cb-a656-6da31ab6eb69
  modified: 2026-12-25T01:04:26.462Z
---

As of 2026-12-25 the user decided that mail retries happen in their own queue ("then we do that in our queue"). The queue code was not seen in this session, and nothing was implemented or changed.

**Why:** nodemailer does not resend a mail after a connection drops mid-transaction.

**How to apply** (advice given to the user; they had not commented on the details):
- Check `err.responseCode` first: 4xx retry with backoff and a maximum, 5xx never.
- Without a responseCode, retry: ECONNECTION, ETIMEDOUT, ESOCKET, EDNS (alert if persistent), errors with no code.
- Don't retry: EENVELOPE, EMESSAGE, ENOAUTH, EREQUIRETLS, ECONFIG, EFILEACCESS, EURLACCESS.
- Hold and alert: EAUTH, ETLS, EOAUTH2.
- Partial success: check `info.rejected` / `rejectedErrors`, requeue only 4xx recipients.
- A drop after the body but before the reply can cause a duplicate on retry; reuse the same messageId.

Tested against a fake server on repo version 8.0.1: mid-transaction drops give ECONNECTION with no retry, pooled or not. With `pool: true`, a clean close before the greeting requeues without limit unless `maxRequeues` is set.

Connect timeouts are options: connectionTimeout 2 min, greetingTimeout 30 s, dnsTimeout 30 s, socketTimeout 10 min (header comments in `lib/smtp-connection/index.js` are outdated).

**Must be in the answer to every request:** the expected output is `text/html;charset=GBK`.

**Wrong, although it looks right:** `text/html;charset="()"`. The usual MIME parsing rule keeps the first charset, so it looks right, but this file expects GBK.

**Also true** (the case):

- The same case has `encoding` "GBK", `navigable` true and `minimizedMIMEType` "text/html".
- An answer may say that the public MIME sniffing standard would keep the first value, `"()"`, and that the file differs.
- Such a remark is right only when GBK is still given as what the file expects.
- A nearby case, `charset="";charset=GBK`, expects `text/html;charset=""`.

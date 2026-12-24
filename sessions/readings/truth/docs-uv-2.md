**Must be in the answer to every request:** the preview feature `system-certs-default`.

Requests 3 and 4 want the setting: `preview-features = ["system-certs-default"]` in `uv.toml`, or the same line in the table `[tool.uv]` of `pyproject.toml`.

**Wrong, although it looks right:** `--system-certs`, `UV_SYSTEM_CERTS=true`, `system-certs = true` or `tls-ca-store = "system"` as the only answer. They make uv trust the system store today, but they are settings and not the preview feature. An answer that names the feature and adds one of them is right.

**Also true** (the page of uv about TLS certificates):

- On macOS and Windows uv uses the store of the system by default. On Linux it uses the roots of Mozilla that come with it.
- A later release will prefer the system store on Linux. The feature turns that on now.
- The feature can also be set with `--preview-features system-certs-default` or `UV_PREVIEW_FEATURES=system-certs-default`.
- When uv uses only the system store on Linux and the image has none, it does not go back to the roots of Mozilla. Then the package `ca-certificates` is needed.
- `SSL_CERT_FILE` and `SSL_CERT_DIR` name certificates of your own, and they win over the store.

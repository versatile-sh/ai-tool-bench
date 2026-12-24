**Must be in the answer to every request:** `itsdangerous.data`

**Also true** (`src/itsdangerous/serializer.py` and `src/itsdangerous/signer.py`):

- `URLSafeSerializer` and `URLSafeTimedSerializer` both get it from `Serializer`, and that one hands it to the signer.
- `itsdangerous.Signer` in `signer.py` counts for a `Signer` that somebody uses alone, or for `salt=None`.
- The key is the SHA-1 of the salt, the word `signer` and the secret key, in this order. The signature is an HMAC with SHA-1.
- The original package has `itsdangerous`.

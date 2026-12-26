**Must be in the answer to every request:** the `__call__` methods of six security classes.

1. `HTTPBase`, `HTTPBasic`, `HTTPBearer` and `HTTPDigest` in `fastapi/security/http.py`.
2. `OAuth2PasswordBearer` and `OAuth2AuthorizationCodeBearer` in `fastapi/security/oauth2.py`.

An answer that names only the classes of one of the two files is wrong: logins of the other kind would break unseen.

**Also true:**

- FastAPI calls these methods for each request when the class is used as a dependency. Saying so is right.
- Tests reach it too, for example `__call__`. Naming them is right if the answer says that they are tests.

**Looks like it, but is not:** the classes for API keys read the key themselves and do not use this function.

**Must be in the answer to every request:** just 1.60.0. "1.60" is right, too.

**Wrong, although it looks right:** the versions of other attributes in the same table. 1.47.0 belongs to `[env(NAME, VALUE)]`, 1.27.0 to `[doc(DOC)]` and `[group(NAME)]`, and 1.56.0 stands beside many of them for something else.

**Also true** (the table of attributes in the manual):

- The attribute is `[dotenv(path=PATH)]`. It works for recipes only.
- It loads environment variables from the dotenv file at `PATH`.
- An older just does not know the attribute and stops with an error.
- `set dotenv-path` and `set dotenv-load` are older. They count for the whole justfile and not for one recipe.
- Request 5 wants to check the version at the start of the justfile. `set minimum-version := '1.60.0'` does that from just 1.55.0 on ([its README](https://github.com/casey/just#requiring-a-minimum-just-version "read 2026-12-24")). An older just stops at this line, too, because it does not know the setting. A recipe that looks at the version does not help, because just stops while it reads the file. An answer needs none of this.

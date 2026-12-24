**Must be in the answer to every request:** the command `cargo xtask bump-init-sh`.

It takes the branch as it is on the remote. In general that is `cargo xtask bump-init-sh upstream/$BRANCH`.

- Request 4 asks which command it is, so the general form is enough there. With its branch it is `cargo xtask bump-init-sh upstream/main`. An answer that uses `upstream/release/1.30` for the final 1.30.0 and says why is right, too.
- Request 5 is about `release/1.29`: `cargo xtask bump-init-sh upstream/release/1.29`.

**Wrong, although it looks right:** changing `rustup-init.sh` by hand, or only a test run with `SNAPSHOTS=overwrite`. That is the old way. `upstream/main` in request 5 is wrong as well.

**Also true** (the page about the release process of rustup):

- The command runs in the root of the repository, after `git fetch upstream`.
- It reads the date, the checksum and the rustup version of the commit and writes them into `rustup-init.sh`. Then it runs the tests of the installer to update the stored text of `rustup-init.sh --help`.
- `main` is for beta releases of X.Y.0. Every other release X.Y.* comes from `release/X.Y`.
- `upstream` is only the name of the remote for `rust-lang/rustup`.
- The version in `Cargo.toml` must be right before, and `CHANGELOG.md` is updated in the same pull request.

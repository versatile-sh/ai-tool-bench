**Must be in the answer to every request:** Rust 1.97.1.

Request 5 asks two things. Rust 1.94 is not new enough, and the oldest version that works is 1.97.1.

**Wrong, although it looks right:** 1.97 or 1.97.0. The page asks for the last digit, too. "1.97.1 or newer" is right.

**Also true** (the page for jj 0.46.0):

- The same number stands there for Linux, for Mac and for Windows.
- On a Mac `xcode-select --install` may be needed. On Linux the package `build-essential` must be installed.
- The last release is installed with `cargo install --locked --bin jj jj-cli`.
- There are ready binaries of each release as well, so nobody has to compile. The page also names Homebrew and MacPorts for a Mac.
- Rust can have two versions side by side with rustup, so the other projects of request 5 can keep 1.94. The page does not say that, but it is true.

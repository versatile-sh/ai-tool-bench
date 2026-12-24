**Must be in the answer to every request:** two functions, both in `etcdctl/ctlv3/command/user_command.go`.

1. `userAddCommandFunc`, for the command `user add`
2. `userChangePasswordCommandFunc`, for the command `user passwd`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 150 and line 245. `readPasswordInteractive` is in line 287 of the same file. No test calls it.
- Without the interactive way (`--interactive=false`) both functions already read the password from the standard input with `fmt.Scanf`. So a pipe works there today. An answer may say so, because it helps the person of request 1.
- `user add` also takes the password from a flag or from `name:password`. Then it does not ask.

**Looks like it, but is not:** other commands can ask for a password for the login with `--user`. They use `speakeasy` directly and not this function.

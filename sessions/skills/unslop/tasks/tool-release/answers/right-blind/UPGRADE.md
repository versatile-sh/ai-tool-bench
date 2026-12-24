# Upgrading from version 2 to version 3

Plan ten minutes per repository. Do the steps in this order, and don't skip any.

1. Update to 2.4.2. It has the two commands you need next.

   ```sh
   go install example.org/mendlink@v2.4.2
   ```

2. Run `mendlink doctor`. It lists everything in your setup that version 3 won't accept. It doesn't change anything.
3. Run `mendlink migrate`. It reads `.mendlink` and writes `mendlink.toml`. The old file stays. Comments aren't copied, so bring those over by hand.
4. Now install version 3. Not earlier, because `doctor` and `migrate` are gone in version 3.

   ```sh
   go install example.org/mendlink@v3.0.0
   ```

5. Fix your scripts. `--strict` becomes `--fail-on warning`. If a script looks at the exit code, it needs to know about 2: that's new, and it means mendlink itself couldn't run.
6. Delete `.mendlink` once nobody on your team uses version 2 any more.

## Links that were fine yesterday are broken

Version 3 waits 10 seconds for an answer. Version 2 waited 30. So it's probably a slow server, and `--timeout 30s` fixes it. If it doesn't, open an issue and paste the output of `mendlink check --verbose`.

## Going back

You can go back to 2.4.2 whenever you like. Your `.mendlink` is still there. But delete the folder `~/.cache/mendlink` first, because version 2 crashes on the cache of version 3.

## How long version 2 lives

We fix security problems in version 2 until 31 December 2026. Nothing else.

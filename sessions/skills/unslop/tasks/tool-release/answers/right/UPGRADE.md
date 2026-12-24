# From version 2 to version 3

This takes about ten minutes for one repository.

## Step by step

Please keep to this order.

1. Update to 2.4.2. This version has two commands that help you with the next steps.

   ```sh
   go install example.org/mendlink@v2.4.2
   ```

2. Run `mendlink doctor`. It lists everything in your setup that version 3 won't accept. It changes nothing.
3. Run `mendlink migrate`. It reads `.mendlink` and writes `mendlink.toml`. The old file stays where it is. Comments are not copied, so move them yourself if you need them.
4. Now install version 3. Not earlier, because `doctor` and `migrate` are gone in version 3.

   ```sh
   go install example.org/mendlink@v3.0.0
   ```

5. Look at your scripts. Replace `--strict` with `--fail-on warning`. If a script checks the exit code, it has to know 2 as well. That one is new and means that mendlink itself could not run.
6. Delete `.mendlink` when nobody in your team uses version 2 any more.

## Links that were fine yesterday are broken today

It's probably a slow server. Version 2 waited 30 seconds for an answer, version 3 waits 10. Try `--timeout 30s`. If that doesn't help, open an issue and add the output of `mendlink check --verbose`, so that we can find out what's wrong.

## Going back

You can go back to 2.4.2 at any time, your `.mendlink` is still there. But delete the folder `~/.cache/mendlink` first. Version 2 crashes when it finds the cache of version 3.

## What happens to version 2

It gets security fixes until 31 December 2026, and nothing else.

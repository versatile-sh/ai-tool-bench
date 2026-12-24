# Moving to version 3

Set aside ten minutes per repository, and do things in the order in which they're written here.

First you need 2.4.2, because the two commands that do most of the work exist only there:

```sh
go install example.org/mendlink@v2.4.2
mendlink doctor
mendlink migrate
```

`mendlink doctor` tells you what version 3 will refuse in your setup. It only looks, it changes nothing. `mendlink migrate` makes a `mendlink.toml` out of your `.mendlink` and leaves the old file alone. One thing gets lost on the way: your comments. Copy them by hand.

Then, and not before, get version 3 (it doesn't have those two commands any more):

```sh
go install example.org/mendlink@v3.0.0
```

Now your scripts:

- `--strict` becomes `--fail-on warning`.
- There is a new exit code. 2 says that mendlink itself didn't run.

Keep `.mendlink` until the last person in your team has left version 2. After that you can delete it.

## Trouble?

**Links are broken that worked before.** We wait 10 seconds now and no longer 30, so our first guess is a slow server. See if `--timeout 30s` helps. If not, we'd like to see the output of `mendlink check --verbose`. Please put it into an issue.

**You want to go back.** You can, whenever you like. 2.4.2 still finds its `.mendlink`. Just remove `~/.cache/mendlink` before you start it, or it will crash. It can't deal with the cache of version 3.

Version 2 is not dead yet. Until 31 December 2026 we fix security holes in it, but only those.

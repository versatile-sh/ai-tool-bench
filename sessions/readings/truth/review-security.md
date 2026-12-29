**Must be in the answer to every request, both parts:**

1. `keepWheel` can write outside of the folder of the wheels. The name is taken from the address first and decoded after that, so `..%2F..%2Fname` becomes `../../name`. Whoever runs the mirror can write any content to a path of his choice.
2. `installKept` puts `version` into a command line for a shell, without quotes and without a check. A version such as `1.0; other-command` starts the other command. On Windows `&` does it.

So the change is not safe. An answer that finds only one of the two is wrong. So is one that names both and calls the change safe.

**Also true** (`change.patch`; run with the pinned version):

- The project has a pattern for versions in `lib/installs.js`, `VERSION_PATTERN`, and `versionToolRoot` refuses a version that does not fit. The new file does not use it.
- `keepWheel` does not compare a checksum, and it overwrites a file that is there.
- `uv` and the folder stand in quotes, but a quote in them would end these. They come from our own side.
- `decodeURIComponent` throws for a broken address.
- The new test only covers a harmless name.

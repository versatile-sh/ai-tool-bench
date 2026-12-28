**Must be in the answer to every request:** `cacheDir`, `Load` of the git loader and `pullComposeArtifact` of the OCI loader.

1. `cacheDir` in `pkg/remote/cache.go` calls `osDependentCacheDir` (line 30).
2. `gitRemoteLoader.Load` (`git.go`, line 100) and `ociRemoteLoader.pullComposeArtifact` (`oci.go`, line 162) call `cacheDir`.

An answer that leaves out one of the two loaders is wrong.

**Also true:**

- `osDependentCacheDir` exists once for Unix systems and once for Windows.
- It is only reached when `XDG_CACHE_HOME` is not set.
- Tests reach it too, for example `TestGitLoaderIgnoresWhatAnEarlierReleaseCached`. Naming them is right if the answer says that they are tests.

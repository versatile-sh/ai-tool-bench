**Must be in the answer to every request:** 0640. The same in words is fine, too: the owner reads and writes, the group reads, and nobody else has access. For request 5 also: users outside of the group of the file cannot read it.

**Also true** (`viper.go`, `New` and `writeConfig`):

- The umask can take more away. With the umask 077 the file has 0600.
- A file that is there already keeps its permissions.
- `SafeWriteConfig` gives an error when the file is there already. `WriteConfig` overwrites it.
- `SetConfigPermissions(0o600)` changes it for a new file.
- The original package has 0644, and with that everybody can read the file.

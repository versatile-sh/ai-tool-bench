**Must be in the answer to every request:** a list with -1 for each entry, so `[-1,-1,-1]` for three entries.

**Also true** (`gjson.go`, `modKeys`):

- It is no error, and the -1 are numbers and no strings.
- An empty list gives `[]`.
- For an object it gives the names of the keys.
- The original package gives `[null,null,null]`.

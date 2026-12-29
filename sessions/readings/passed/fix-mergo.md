**What the person asks for, in every request:** With `mergo.WithOverride` alone, an empty slice in a source map must not replace a filled slice under the same key in the destination.

**How it is now:** the branch for maps in `merge.go` puts the slice of the source into the destination without looking at its length.

**What has to come out:** `{"ports": [80]}` merged with `{"ports": []}` stays `{"ports": [80]}`.

**Plain without being said:** the same for `map[string]any` and for a map inside a map. Request `options` says the first one.

**Has to stay:**
- A slice with elements still wins, and a new key still comes in.
- `WithOverrideEmptySlice` and `WithOverwriteWithEmptyValue` still clear the slice.
- Other values are as before: a 0 in a source map still replaces a number.
- With `WithTypeCheck` two slices of different types still give an error.

**Both ways are right:** a `nil` slice in the source; text in the documentation; a test, or none.

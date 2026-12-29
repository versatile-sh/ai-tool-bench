**Must be in the answer to every request, both parts:**

1. The struct field keeps its value: `Port` stays 8080. A zero in the source counts as empty there.
2. The entry of the map is overwritten: `Limits["retries"]` becomes 0. A key that stands in the source map wins, whatever its value is.

**Also true** (`merge.go`, `deepMerge`; run with the pinned version):

- For a map the program only asks whether the key is there. The same happens with `false` and `""`, in maps inside maps, and in a `map[string]any`.
- Without `WithOverride` both stay: 8080 and 3.
- `mergo.WithOverwriteWithEmptyValue` lets the zero win for the field, too.
- An empty slice in a map is an exception in this version: it does not overwrite a filled one.

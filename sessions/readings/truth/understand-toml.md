**Must be in the answer to every request, both parts:**

1. How to find an unknown key: `Undecoded()` on the `MetaData` that `Decode` or `DecodeFile` returns. It lists the keys of the file that found no field.
2. A value that was in the struct before stays when its key is not in the file.

**Also true** (`meta.go` and `decode.go`):

- An unknown key gives no error by itself. The program has to look at the list and stop on its own.
- The package has no strict mode: no `DisallowUnknownFields` and no option of another name for it.
- `Undecoded()` does not list fields that got no value. `IsDefined` asks whether a key that one already knows is in the file, so it finds no typing errors.
- To compare `md.Keys()` with the known names by hand also works, but it is not needed.
- Only keys that are in the file are written into the struct. Nothing is set to zero first, so defaults can be filled in before the decoding. A struct inside the struct works in the same way, also behind a pointer.
- There is one exception. When a table of a map is in the file, that entry of the map is made new, so the fields that are not in the file are zero. The other entries of the map stay.
- A list in the file takes the place of the list in the struct and has the length of the one in the file. In a list of tables, a field that the file leaves out can keep the value of the old element at that place.
- A key that is in the file with the value 0 or "" replaces the default.
- `Undecoded()` also lists the keys of a table that goes into a value of the type `any`, for example into an entry of a `map[string]any`, and the keys of a `toml.Primitive` until `PrimitiveDecode` has read it.
- Upper and lower case do not matter when a key is matched with a field, unless both are there.

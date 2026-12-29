**Must be in the answer to every request, both parts:**

1. The list ends at the first number that is missing. With 0, 1 and 3 the slice has two elements, and the one with number 3 is left out. There is no error. (In the request `template` 0, 1 and 3 give two elements in the same way.)
2. The numbers have to start at 0. A list that starts at 1 gives an empty slice, again without an error.

**Also true** (`env.go`, `doParseSlice`; run with the pinned version):

- The program counts up from 0 as long as it finds a variable that starts with `SERVERS_<number>_`. It never looks for a later number.
- Elements that the slice already had before are kept: the list is as long as the longer of the two.
- `envPrefix:"SERVERS"` and `envPrefix:"SERVERS_"` mean the same here, because the underscore is added when it is missing.

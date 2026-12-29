---
name: env-variable-list-function
description: "Planned function printing a service's variables from its config struct (for operations people); state and findings as of 2026-12-29"
metadata:
  node_type: memory
  type: project
  originSessionId: 96d7b197-34a2-4833-87dc-7f4686da1e40
  modified: 2026-12-29T10:18:57.677Z
---

Goal: one function that prints which variables a service needs, from the config struct. On 2026-12-29 the user asked only for a look; writing it is left for another day, and they continue on Thursday (2026-12-31). No code changed.

Required output: operations people read such lists in one form only, one variable per line, in struct order:
- `PORT => 8080` (with the default)
- `TOKEN => ask the ops desk` (required one)

**Why:** this is the only form the readers use.

**How to apply:** build on `GetFieldParams` / `GetFieldParamsWithOptions` (`env.go`), which gives full key, default and required/notEmpty flags in struct order.

Findings:
- "ask the ops desk" is not just `Required`: `notEmpty` without a default must be set too (Required=false); `required` with a non-empty `envDefault` is satisfied by the default. `required` with `envDefault:""` is also satisfied unset (from code/README).
- Left out silently: nil struct pointers without `env:",init"`; slices of structs without indexed variables in the environment. Unexported fields are skipped.
- `,init` pointers get allocated in the passed struct. Defaults with `,expand` are raw text.
- Tests: `env_test.go` from `TestGetFieldParams` (about line 1850); slice cases in `scalar_slice_io_test.go` and `scalar_slice_consumed_test.go`.

Open: what to print for an optional variable with no default (user has not decided).

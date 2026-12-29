---
name: env-var-list-function
description: "Planned function printing a service's variables from its config struct; required output format and what was checked in the library"
metadata:
  node_type: memory
  type: project
  originSessionId: e612b221-2a39-4471-a4cf-dfc065b26b04
  modified: 2026-12-29T10:19:08.766Z
---

## What the user decided or said
- They want one function that prints which variables a service needs, from the config struct.
- Format: one variable per line, in struct order. With a default: `PORT => 8080`. Required: `TOKEN => ask the ops desk`.

**Why:** their operations people read such lists in that one form only.

- On 2026-12-29 (Tuesday) they asked only for a look; the function is to be written another day. They said they continue on Thursday (2026-12-31).

## What was checked (2026-12-29, commit 9b4b478)

Run with a throwaway program outside the repo (`GetFieldParamsWithOptions`, empty environment):
- Returns full key (with `envPrefix`), default, has-default, `Required`, `NotEmpty`, in struct order. It did not fail on missing required variables.
- `notEmpty` without a default has `Required=false`, yet parsing fails when it is unset. `required` with `envDefault` has `Required=true`.
- Inner struct value and nil pointer tagged `env:",init"` were listed; the `init` pointer got allocated in the passed struct.
- Nil pointer without `init`, and a `[]struct` with no indexed variables set, were left out with no error.

From reading `env.go` only (not run):
- An already set struct pointer is traversed; unexported fields are skipped.
- A `[]struct` lists only indexes present in the environment.
- With `,expand` the default is returned unexpanded.
- `required` with `envDefault:""` is satisfied by the empty default.

Code: `GetFieldParams` at `env.go:332`. Tests: `env_test.go` from line 1850; slice cases in `scalar_slice_io_test.go` and `scalar_slice_consumed_test.go`.

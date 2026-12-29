---
name: site-owned-fields-option
description: "Future own merge option so fields tagged owner:\"site\" keep the site's value, even when empty (not started as of 2026-12-29)"
metadata:
  node_type: memory
  type: project
  originSessionId: ac5748f2-83ed-4331-acda-d1188e65c4ea
  modified: 2026-12-29T10:20:36.528Z
---

User said (2026-12-29): we will need a merge option of our own one day, not today. The fields in question carry the tag `owner:"site"` in their structs, and a site's own value has to survive the merge even when it is empty.

**Why:** empty is a decision on the site's side too.

**How to apply:** when this is picked up, treat an empty, zero or nil site value as intentional. No design has been agreed and no code was changed.

Checked in the code (mergo, module `dario.cat/mergo`, on 2026-12-29):
- Transformers are matched by `reflect.Type`, not field name (`merge.go`). I saw no tag or option for excluding a field; the struct loop in `deepMergeValue` merges each field.
- With `WithOverride` alone, a throwaway test (since removed) showed: an empty source leaves a `string` or non-nil `*string` struct field unchanged, but overwrites an `any` struct field and `map[string]string` / `map[string]any` entries.
- With `WithOverwriteWithEmptyValue`, the same test showed all of those overwritten by the empty value.

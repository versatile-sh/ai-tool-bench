---
name: site-owned-fields-merge-option
description: "Planned (not started) mergo option so fields tagged owner:\"site\" survive a merge, even when empty"
metadata:
  node_type: memory
  type: project
  originSessionId: 33aa7dc9-803a-49d0-9d6c-8be7c30b86c3
  modified: 2026-12-29T10:20:29.283Z
---

The user expects to need their own mergo option one day to leave out single fields. As of 2026-12-29 it is not started, and they said "not today".

Requirement from the user: the fields carry the struct tag `owner:"site"` in their structs. A site's own value must survive the merge even when it is empty.

**Why:** an empty value is a deliberate decision by the site too.

**How to apply:** skip tagged fields outright, never by an emptiness check. My suggestion (not yet agreed or tested): check the tag in the struct loop of `deepMergeValue` in `merge.go` before recursing, and test structs held in maps and slices and embedded structs. Existing workarounds don't select by tag: transformers match on `reflect.Type` only.

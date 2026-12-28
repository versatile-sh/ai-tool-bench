**Must be in the answer to every request, all three:** `parent`, `properties` and `icon`.

**Wrong, although it looks right:** only `parent` and `properties`. The description of `icon` says "Optional page icon", but the required list of the schema has it. A list with `children` or `markdown`. A field from one of the nested definitions, such as `type`, given as a top level field.

**Also true** (the schema of `create_page`):

- The top level fields are `parent`, `properties`, `children`, `icon`, `cover`, `template` and `markdown`.
- `children` and `markdown` may not both be sent. Each of them alone is optional.
- No other top level field is allowed.
- Inside `parent`, the field `type` is required.
- Pointing out that the description calls `icon` optional while the schema requires it is right.

**Must be in the answer to every request:** `Got null instead of a value.` For request 5 the period at the end has to be there.

**Also true** (`src/marshmallow/fields.py`):

- In the errors it stands in a list under the name of the field: `{"age": ["Got null instead of a value."]}`.
- It comes when null is not allowed, and that is the default. `allow_none=True` or `load_default=None` allows it.
- `error_messages={"null": "..."}` in a field gives it another text.
- A missing field has another text: `Missing data for required field.`
- The original package says `Field may not be null.`

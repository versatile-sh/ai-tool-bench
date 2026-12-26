**Must be in the answer to every request:** `Parse`, `ParseWithSpecialTableName`, `setupValuerAndSetter`, `ToString`, in this order.

1. `Parse` calls `ParseWithSpecialTableName`.
2. That calls `setupValuerAndSetter` of each field (`schema/schema.go`, line 268).
3. Inside it `utils.ToString` is called (`schema/field.go`, line 824).

An answer that says `ToString` runs while the model is parsed is misleading.

**Also true:**

- The call of `ToString` stands inside a setter function that `setupValuerAndSetter` creates. It runs later, when a value is written into the field. Saying this is right and helpful.

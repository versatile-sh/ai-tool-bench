**Must be in the answer to every request:** `Parse`, `ParseWithSpecialTableName`, `ParseField`, `CheckTruth`, in this order.

1. `Parse` calls `ParseWithSpecialTableName` (`schema/schema.go`, line 135).
2. That calls `ParseField` of `Schema` for each struct field (line 222).
3. `ParseField` calls `utils.CheckTruth` (`schema/field.go`, from line 126).

An answer that skips `ParseField` is wrong: the tags are read there.

**Looks like it, but is not:** `Statement.ParseWithSpecialTableName` is a different function and is not on the way from `Parse`.

**Must be in the answer to every request:** `ParseWithSpecialTableName` in `schema/schema.go`, then `Parse` and the method of `Statement` with the same name.

1. `ParseWithSpecialTableName` calls `parseRelation` (line 385).
2. `Parse` in `schema/schema.go` and `Statement.ParseWithSpecialTableName` in `statement.go` call it.

An answer that names only the first one is wrong. An answer that mixes up the two functions called `ParseWithSpecialTableName` sends the reader to the wrong file.

**Also true:**

- Almost every database operation parses a model, so the effect reaches far. Saying so is right.

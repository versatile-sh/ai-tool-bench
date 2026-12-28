**Must be in the answer to every request:** `NewPreparedStmtDB`, `Open` and `Session`.

1. `NewPreparedStmtDB` in `prepare_stmt.go` calls `stmt_store.New` (line 33).
2. `Open` (`gorm.go`, line 230) and `Session` of `DB` (line 306) call `NewPreparedStmtDB`.

An answer that names a function called `New` of another package, or leaves out `Session`, is wrong.

**Also true:**

- Both only do it when `PrepareStmt` is set.

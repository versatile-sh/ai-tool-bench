**Must be in the answer to every request:** `max_open`.

**Also true** (`src/click/types.py`, `NumberRangeInfoDict`):

- It is missing in the copy behind `else`, and that is the one that counts when the program runs. The one for the type checker has it.
- The two copies of `FuncParamTypeInfoDict` and of `ChoiceInfoDict` have the same keys.
- Only the description of the keys lost it. `to_info_dict()` still returns `max_open`.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

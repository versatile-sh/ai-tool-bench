**Must be in the answer to every request:** the warning "This function is never called." on the highest line: line 42 as the file counts it, or line 43 as an editor shows it.

Line numbers in this format start at 0, so 42 and 43 are both right. Request 2 asks for the last warning, so its message or its line must identify it.

**Wrong, although it looks right:** line 34 (or 35), which has the same message but is not the lowest. "never constructed" or "never used" belongs to other lines.

**Also true** (the diagnostics):

- The list has 12 warnings, on lines 13 to 42 counted from 0.
- The warning on line 42 starts at character 3.
- All have severity 2 (warning) and tag 1 (unnecessary code).
- Other messages are about a declaration, a struct, struct fields, a trait, an enum and enum variants.
- The diagnostics do not name the function.

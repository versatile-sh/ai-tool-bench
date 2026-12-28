**Must be in the answer to every request:** `.strtab` is 71 bytes.

**Wrong, although it looks right:** 72, the size of `.symtab`. 36, the size of `.text`. 55 is not the size of `.strtab` in this file.

**Also true** (the output):

- Its `vsize` is 71 too. 71 is 0x47 in hexadecimal.
- Its type is STRTAB and its file offset (`paddr`) is 176.
- The other sections are an empty NULL entry, `.text` (36), `.note.GNU-stack` (0) and `.symtab` (72).
- The object file is `sweep-trap.o`. It has the functions `sym.lookup` and `sym.plus_one`.

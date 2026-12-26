**Must be in the answer to every request:** the three find functions and `inferFlashPath`.

1. `findFlashOnLinux`, `findFlashOnWindows` and `findFlashOnMac` call `findSync` (`app/src/helpers/inferFlash.ts`).
2. `inferFlashPath` calls all three.

An answer that leaves out one of the three systems is wrong.

**Also true:**

- `app/src/main.ts` calls `inferFlashPath` further up. Naming it is right.

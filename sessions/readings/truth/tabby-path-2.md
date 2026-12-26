**Must be in the answer to every request:** `attach`, `configureColors`, `generatePalette`, `rgbToHex`, in this order.

1. `XTermFrontend.attach` calls `configureColors` (line 413).
2. That calls `generatePalette` (line 715).
3. That calls `rgbToHex` (`generatePalette.ts`, lines 127 and 140).

An answer that says `labToRgb` calls `rgbToHex` is wrong: both are called by `generatePalette`, one with the result of the other.

**Also true:**

- The palette is only made when the setting to generate it is on.

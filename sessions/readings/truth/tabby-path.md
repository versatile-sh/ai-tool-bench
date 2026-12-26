**Must be in the answer to every request:** `attach`, `configureColors`, `generatePalette`, `labToRgb`, in this order.

1. `XTermFrontend.attach` calls `configureColors` (line 413).
2. That calls `generatePalette` (line 715).
3. That calls `labToRgb` (`generatePalette.ts`, lines 127 and 140).

An answer that puts `rgbToHex` between `generatePalette` and `labToRgb` is wrong: `rgbToHex` gets the result and does not call it.

**Also true:**

- The palette is only made when the setting to generate it is on.

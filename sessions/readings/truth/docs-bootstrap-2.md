**Must be in the answer to every request:** the class `font-tabular-nums`. With a dot in front it is right, too.

**Wrong, although it looks right:**

- `font-monospace`. It changes the font, and requests 4 and 5 rule it out.
- `tabular-nums` as the name of a class. Bootstrap has no such class.
- "Bootstrap has no class for this", or CSS of your own as the only answer.

**Also true** (the page of Bootstrap 6 about `font-variant-numeric`, version 6.0.0-alpha.2):

- The class sets `font-variant-numeric: tabular-nums`. The font stays the same.
- The page calls it useful for prices, phone numbers, opening hours, timers and similar things.
- It depends on the font. Most system fonts have such digits. When a font has none, the browser shows its normal digits.
- The class is new in version 6. The page does not say that, but Bootstrap 5.3.8 has no such class.
- `text-end` can stand beside it, so the amounts are aligned on the right as well.

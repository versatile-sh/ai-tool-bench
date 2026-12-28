**Must be in the answer to every request:** in dark mode primary is `zinc-50`. As a css variable that is `0 0% 98%`.

Every request asks for the light value too: `zinc-900`, or `240 5.9% 10%`.

**Wrong, although it looks right:** `zinc-800` or `zinc-950` for either mode. The two values the other way round. The values of `primary-foreground` given as those of primary.

**Also true** (the theme):

- `primary-foreground` is `zinc-50` in light mode and `zinc-900` in dark mode. The two swap.
- So primary goes from almost black to almost white, which makes the button look inverted.
- The css variables say the same: `240 5.9% 10%` in light and `0 0% 98%` in dark.
- In dark mode the background is `zinc-950`.

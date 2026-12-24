**Must be in the answer to every request:** 3. A command with exactly 3 differences is still suggested.

**Also true** (`command.go`, `findSuggestions` and `SuggestionsFor`):

- It is the Levenshtein distance: a letter too much, a missing letter and a wrong letter each count as 1. Two swapped letters count as 2.
- Small and capital letters count as the same.
- A command that begins with the typed text is suggested at any distance. So is one that has the typed text in `SuggestFor`.
- cobra puts the 3 in when `SuggestionsMinimumDistance` is 0 or less.
- The original package has 2.

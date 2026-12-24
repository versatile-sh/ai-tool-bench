**Must be in the answer to every request, both parts:**

1. A month has 30.4375 days. The same number in another form is right, too, such as 2,629,800,000 milliseconds or 30 days and 10.5 hours. "About 30.4 days" is right for the request "price"; the requests "month" and "trial" want the exact number.
2. The option `fallbacks` with an array that has `en` in it: `fallbacks: ['en']`.

**Also true** (`humanize-duration.js`, `unitMeasures` and `getLanguage`; `README.md`):

- The number is a year of 365.25 days divided by 12.
- 30 days are a little less than one month here, so they come out as "4 weeks, 2 days". 31 days come out as "1 month, 13 hours, 30 minutes".
- The option `unitMeasures` changes the length. It takes the place of the whole table, so every unit that is shown has to be in it. With `unitMeasures: { mo: 30 * 24 * 60 * 60 * 1000 }` alone, 30 days come out as "0 seconds". Together with `units: ['mo']` they come out as "1 month". `units` and `round` change what is shown.
- `fallbacks` is tried in its order when the language in `language` is not known. It has to be an array with at least one element, otherwise the library throws an error. A text such as `'en'` is refused.
- Without it, an unknown language gives the error "No language found."
- The default of `language` is `en`, but it only counts when nobody passes another one.

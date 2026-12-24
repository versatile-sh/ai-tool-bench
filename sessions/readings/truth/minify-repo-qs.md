**Must be in the answer to every request:** the yearly stocktaking form posts 1,140 fields, which is more than 1000. This reason alone is enough, also without the exact number of fields. When the answer also says what follows for a change to 1000, it must be that this form breaks or loses fields.

**Also true** (`lib/parse.js`):

- By default qs drops everything after the limit and says nothing. With 1000 the last 140 fields would be missing. With `throwOnLimitExceeded: true` there would be an error.
- A call can have its own number: `qs.parse(text, { parameterLimit: 1200 })`. So the default could go back when the place that reads this form sets it.
- The original package has 1000.

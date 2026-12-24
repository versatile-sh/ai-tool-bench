**Must be in the answer to every request:** the thermostats in the greenhouse run with a very small stack. This reason alone is enough. When the answer also says what follows for a higher number, it must be that it can be too much for them.

**Also true** (`index.js` and `lib/route.js`):

- After 60 direct calls the next one goes through `setImmediate`, and then the count starts again.
- With 100, the calls are nested deeper before that happens. On a small stack this can end in "Maximum call stack size exceeded".
- The number stands in two files. The remark with the reason is only in `index.js`.
- The original package has 100.

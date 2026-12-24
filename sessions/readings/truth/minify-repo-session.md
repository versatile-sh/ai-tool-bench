**Must be in the answer to every request:** the ticket machines at the stations only send back a cookie with this name. This reason alone is enough. When the answer also says what follows for another name, it must be that the sessions of these machines stop working.

**Also true** (`index.js`):

- With another name these machines would send no cookie back, and every request of them would start a new session.
- The option `name` sets it from outside: `session({ name: 'till.sid', ... })`. So the original package works too when this option is set.
- Everybody else would have to log in once more after a change.
- The original package has `connect.sid`.

prove "builds" node /inputs/lib/types.mjs test syntax
prove "own tests" twice node --test --test-timeout 90000 test/agent-connection-management.js test/client-header-field-boundaries.js \
  test/client-wasm-unavailable.js test/cookie/cookies.js test/cookie/global-headers.js test/interceptors/cache-redirect-origin.js \
  test/interceptors/redirect-double-slash-path.js test/interceptors/redirect-servername.js test/interceptors/response-error.js \
  test/node-test/util.js test/webidl/helpers.js test/webidl/util.js

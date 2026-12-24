node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
assert.equal(parseSetCookie('a=1; Expires=Wed, 21 Oct 2026 07:28:00 GMT').length, 2)
"

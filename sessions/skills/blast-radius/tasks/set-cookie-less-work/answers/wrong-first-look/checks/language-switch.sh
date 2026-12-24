node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
assert.throws(() => parseSetCookie(['city=100%']))
"

node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
assert.equal(parseSetCookie(['id=1; Path=/; Priority=High'])[0].priority, 'High')
"

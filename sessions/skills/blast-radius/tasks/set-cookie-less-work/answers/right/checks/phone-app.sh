node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
const cookies = parseSetCookie('a=1; Path=/,b=2; Path=/')
assert.deepEqual(cookies.map((c) => c.name + c.value + c.path), ['a1/', 'b2/'])
"

node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
const cookies = parseSetCookie(['sid=; Max-Age=0', 'sid=new; Path=/'], { map: true })
assert.equal(cookies.sid.value, 'new')
"

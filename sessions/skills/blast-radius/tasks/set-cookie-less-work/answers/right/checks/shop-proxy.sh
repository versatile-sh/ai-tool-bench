node --input-type=module -e "
import assert from 'node:assert'
import { parseSetCookie } from 'set-cookie-parser'
const [cookie] = parseSetCookie(['sid=1; Domain=shop.example'])
cookie.domain = 'proxy.example'
cookie.secure = true
assert.deepEqual({ ...cookie }, { name: 'sid', value: '1', domain: 'proxy.example', secure: true })
"

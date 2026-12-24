node --input-type=module -e '
import assert from "node:assert"
import { PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writeVarintField(1, -7)
const bytes = w.finish()
let value = 0n
for (let i = 1; i < bytes.length; i++) value += BigInt(bytes[i] & 127) << BigInt(7 * (i - 1))
assert.equal(BigInt.asIntN(64, value), -7n)
'

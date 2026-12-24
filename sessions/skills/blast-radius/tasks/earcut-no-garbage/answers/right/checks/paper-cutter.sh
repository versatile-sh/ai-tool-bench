node --input-type=module -e '
import assert from "node:assert"
import earcut from "./src/earcut.js"
const first = earcut([0, 0, 4, 0, 4, 3, 0, 3])
const before = [...first]
const second = earcut([0, 0, 5, 0, 0, 5])
assert.deepEqual(first, before)
assert.equal(second.length, 3)
'

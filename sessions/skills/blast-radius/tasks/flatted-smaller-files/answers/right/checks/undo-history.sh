node --input-type=module -e '
import assert from "node:assert"
import { parse, stringify } from "./esm/index.js"
let step = null
for (let i = 0; i < 50000; i++) step = { text: "step " + i, before: step }
let n = 0
for (let one = parse(stringify(step)); one; one = one.before) n++
assert.equal(n, 50000)
'

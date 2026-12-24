node --input-type=module -e '
import assert from "node:assert"
import { parse, stringify } from "./esm/index.js"
const words = ["closure", "constructor", "prototype", "toString"].map((word) => ({ word, text: "the word " + word }))
assert.deepEqual(parse(stringify(words)), words)
'

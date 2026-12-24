node --input-type=module -e '
import assert from "node:assert"
import { PbfReader, PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writePackedFloat(1, [1, 2.5, 4])
const r = new PbfReader(new Uint8Array(w.finish()).buffer)
r.nextField()
assert.deepEqual(JSON.parse(JSON.stringify(r.readPackedFloat())), [1, 2.5, 4])
'

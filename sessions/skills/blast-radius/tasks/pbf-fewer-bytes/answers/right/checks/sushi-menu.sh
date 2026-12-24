node --input-type=module -e '
import assert from "node:assert"
import { PbfReader, PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writeStringField(1, "サーモン握り")
const r = new PbfReader(w.finish())
r.nextField()
assert.equal(r.readString(), "サーモン握り")
'

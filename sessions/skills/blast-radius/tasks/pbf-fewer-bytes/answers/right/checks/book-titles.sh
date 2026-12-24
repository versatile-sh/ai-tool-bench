node --input-type=module -e '
import assert from "node:assert"
import { PbfReader, PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writeMessage(1, () => { w.writeVarintField(1, 7); w.writeStringField(2, "Emma") }, null)
const r = new PbfReader(w.finish())
r.nextField()
assert.equal(r.readMessage((tag, book, pbf) => tag === 2 && (book.title = pbf.readString()), {}).title, "Emma")
'

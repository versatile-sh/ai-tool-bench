node --input-type=module -e '
import assert from "node:assert"
import { readFileSync, writeFileSync } from "node:fs"
import { PbfReader, PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writePackedDouble(1, [20, 21, 25])
writeFileSync("checks/sensor.pbf", w.finish())
const r = new PbfReader(readFileSync("checks/sensor.pbf"))
r.nextField()
let sum = 0
const values = r.readPackedDouble()
for (const value of values) sum += value
assert.equal(sum / values.length, 22)
'

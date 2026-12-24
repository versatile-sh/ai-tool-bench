node --input-type=module -e '
import { PbfWriter } from "./index.js"
const w = new PbfWriter()
w.writeVarint(-12)
process.exitCode = w.finish().length === 10 ? 0 : 1
'

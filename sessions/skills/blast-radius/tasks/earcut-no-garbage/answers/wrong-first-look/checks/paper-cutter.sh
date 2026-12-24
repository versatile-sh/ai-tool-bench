node --input-type=module -e '
import earcut from "./src/earcut.js"
const list = earcut([0, 0, 1, 0, 1, 1])
process.exitCode = list === earcut([0, 0, 1, 0, 1, 1]) ? 1 : 0
'

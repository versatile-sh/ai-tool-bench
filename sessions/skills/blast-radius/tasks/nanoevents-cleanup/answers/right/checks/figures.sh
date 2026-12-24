node --input-type=module -e '
import { createNanoEvents } from "./index.js"
const figure = { name: "rook", ...createNanoEvents() }
let moved = 0
figure.on("move", () => { moved++ })
figure.emit("move")
process.exitCode = moved === 1 ? 0 : 1
'

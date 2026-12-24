node --input-type=module -e '
import { createNanoEvents } from "./index.js"
const table = createNanoEvents()
const heard = []
table.on("join", player => { table.on("join", other => heard.push(player + " hears of " + other)) })
table.emit("join", "a")
table.emit("join", "b")
if (heard.join() !== "a hears of b") { console.log(heard); process.exit(1) }
'

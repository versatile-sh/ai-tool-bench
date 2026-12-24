node --input-type=module -e '
import assert from "node:assert"
import { readFileSync } from "node:fs"
import { stringify } from "./esm/index.js"
const self = {}
new Function("self", readFileSync("min.js", "utf8"))(self)
const courses = [{ title: "Yoga", day: "Monday" }, { title: "Chess for beginners", day: "Friday" }]
assert.deepEqual(self.Flatted.parse(stringify(courses)), courses)
'

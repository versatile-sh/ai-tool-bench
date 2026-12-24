node --input-type=module -e '
import { writeFileSync } from "node:fs"
import { stringify } from "./esm/index.js"
writeFileSync("checks/visits.txt", stringify([{ page: "/", visitor: "Ann" }, { page: "/cart", visitor: "Bob" }]))
' && PYTHONPATH=python python3 -B -c '
from flatted import parse
names = [visit["visitor"] for visit in parse(open("checks/visits.txt").read())]
assert names == ["Ann", "Bob"], names
'

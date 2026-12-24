node --input-type=module -e '
import assert from "node:assert"
import earcut from "./src/earcut.js"
const plan = [0, 0, 20, 0, 20, 20, 0, 20, 2, 2, 2, 6, 6, 6, 6, 2, 10, 10, 10, 15, 15, 15, 15, 10]
const holes = [4, 8]
for (const height of [0, 3, 6]) {
  const points = []
  for (let i = 0; i < plan.length; i += 2) points.push(plan[i], plan[i + 1], height)
  assert.equal(earcut(points, holes, 3).length, 42)
}
'

node --input-type=module -e '
import assert from "node:assert"
import earcut, { flatten } from "./src/earcut.js"
const [x, y] = [3459812.35, 5742207.1]
const house = [[x, y], [x + 10.3, y], [x + 10.3, y + 8.4], [x, y + 8.4]]
const { vertices: v, holes, dimensions } = flatten([house])
const t = earcut(v, holes, dimensions)
let area = 0
for (let i = 0; i < t.length; i += 3) {
  const [a, b, c] = [2 * t[i], 2 * t[i + 1], 2 * t[i + 2]]
  area += Math.abs((v[b] - v[a]) * (v[c + 1] - v[a + 1]) - (v[c] - v[a]) * (v[b + 1] - v[a + 1])) / 2
}
assert.equal(area.toFixed(1), "86.5")
'

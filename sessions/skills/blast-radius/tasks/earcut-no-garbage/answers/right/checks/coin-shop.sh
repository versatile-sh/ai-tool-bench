node --input-type=module -e '
import earcut from "./src/earcut.js"
const rim = []
for (let i = 0; i < 120; i++) rim.push(Math.cos(-i * Math.PI / 60), Math.sin(-i * Math.PI / 60))
const t = earcut(rim)
let hidden = 0
for (let i = 0; i < t.length; i += 3) {
  const [ax, ay, bx, by, cx, cy] = [t[i], t[i + 1], t[i + 2]].flatMap((n) => [rim[2 * n], rim[2 * n + 1]])
  if ((bx - ax) * (cy - ay) - (by - ay) * (cx - ax) <= 0) hidden++
}
process.exitCode = t.length === 354 && hidden === 0 ? 0 : 1
'

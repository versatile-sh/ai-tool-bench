import assert from 'node:assert/strict'
import test from 'node:test'
import earcut, { deviation, flatten } from '../src/earcut.js'

const circle = (n, way) => Array.from({ length: n }, (_, i) => [Math.cos(way * i * 2 * Math.PI / n), Math.sin(way * i * 2 * Math.PI / n)]).flat()

test('land-office', () => {
  const outline = [[3459812.35, 5742207.1], [3459818.55, 5742207.1], [3459818.55, 5742210], [3459812.35, 5742210]]
  assert.deepEqual(Array.from(flatten([outline]).vertices), outline.flat())
})

test('paper-cutter', () => {
  const pieces = [[0, 0, 7, 0, 7, 7], [0, 0, 2, 0, 2, 2, 0, 2], circle(12, 1)]
  const lists = pieces.map((piece) => earcut(piece))
  assert.deepEqual(lists.map((list) => list.length), [3, 6, 30])
  lists.forEach((list, i) => assert.ok(deviation(pieces[i], null, 2, list) < 1e-9))
})

test('coin-shop', () => {
  const [there, back] = [circle(120, 1), circle(120, -1)].map((rim) => {
    const list = earcut(rim)
    let area = 0
    for (let i = 0; i < list.length; i += 3) {
      const [a, b, c] = list.slice(i, i + 3)
      area += rim[2 * a] * (rim[2 * b + 1] - rim[2 * c + 1]) + rim[2 * b] * (rim[2 * c + 1] - rim[2 * a + 1]) + rim[2 * c] * (rim[2 * a + 1] - rim[2 * b + 1])
    }
    return area
  })
  assert.ok(there > 6 && back > 6)
})

test('tower-block', () => {
  const holes = [4, 7]
  const floor = (z) => [0, 0, z, 9, 0, z, 9, 9, z, 0, 9, z, 1, 1, z, 1, 3, z, 3, 1, z, 5, 5, z, 5, 7, z, 7, 5, z]
  earcut(floor(0), holes, 3)
  assert.deepEqual(holes, [4, 7])
  earcut(floor(3), holes, 3)
})

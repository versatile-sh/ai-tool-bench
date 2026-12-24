import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { Worker } from 'node:worker_threads'

const repo = process.env.VERSION_BEFORE ?? '/work/repo'
const library = join(repo, 'src/earcut.js')
const { default: earcut, deviation, flatten, lastDeviation } = await import(library)

function around (count, radius, clockwise) {
  const points = []
  for (let i = 0; i < count; i++) {
    const angle = 2 * Math.PI * i / count
    const far = radius(i)
    points.push(far * Math.cos(angle), far * Math.sin(clockwise ? -angle : angle))
  }
  return points
}

const rectangle = (width, height) => [0, 0, width, 0, width, height, 0, height]
const star = (count) => around(2 * count, (i) => i % 2 ? 4 : 9, false)

function sizes (triangles, points, dimensions = 2) {
  const out = []
  for (let i = 0; i < triangles.length; i += 3) {
    const [a, b, c] = [triangles[i], triangles[i + 1], triangles[i + 2]].map((n) => n * dimensions)
    out.push(((points[b] - points[a]) * (points[c + 1] - points[a + 1]) - (points[b + 1] - points[a + 1]) * (points[c] - points[a])) / 2)
  }
  return out
}

function covers (triangles, points, holes, dimensions = 2) {
  assert.ok(triangles.length > 0 && triangles.length % 3 === 0)
  assert.ok(deviation(points, holes, dimensions, triangles) < 1e-9)
}

export function cityMap () {
  const drawn = []
  const outlines = [
    [[[0, 0], [4096, 0], [4096, 4096], [0, 4096]], [[100, 100], [100, 200], [200, 200], [200, 100]]],
    [[[5, 5], [905, 5], [905, 77], [5, 405]]]
  ]
  for (const outline of outlines) {
    const { vertices, holes, dimensions } = flatten(outline)
    drawn.push([new Float32Array(vertices), new Uint16Array(earcut(vertices, holes, dimensions))])
  }
  covers(drawn[0][1], drawn[0][0], [4])
  covers(drawn[1][1], drawn[1][0])
  assert.deepEqual([...drawn[1][0]], outlines[1].flat(2))
}

export function landOffice () {
  const corner = [3459812.35, 5742207.1]
  for (const [width, height] of [[10.3, 8.4], [6.2, 2.9], [23.7, 11.6]]) {
    const outline = [[0, 0], [width, 0], [width, height], [0, height]].map(([x, y]) => [corner[0] + x, corner[1] + y])
    const { vertices, holes, dimensions } = flatten([[...outline, outline[0]]])
    const area = sizes(earcut(vertices, holes, dimensions), vertices).reduce((sum, one) => sum + Math.abs(one), 0)
    assert.equal(area.toFixed(1), (width * height).toFixed(1))
  }
}

export function paperCutter () {
  const pieces = [rectangle(3, 4), star(6), rectangle(9, 2), star(20)]
  const lists = pieces.map((piece) => earcut(piece))
  for (const [i, piece] of pieces.entries()) {
    assert.equal(lists[i].length, 3 * (piece.length / 2 - 2))
    covers(lists[i], piece)
  }
}

export async function mapWorkers () {
  const polygons = [rectangle(7, 7), star(9), star(30), rectangle(1, 5)]
  const worker = new Worker(`
    const { parentPort, workerData } = require('node:worker_threads')
    import(workerData).then(({ default: earcut }) => {
      parentPort.on('message', (polygon) => parentPort.postMessage(earcut(polygon)))
    })
  `, { eval: true, workerData: library })
  const lists = []
  try {
    await new Promise((resolve, reject) => {
      worker.on('error', reject)
      worker.on('message', (list) => { if (lists.push(list) === polygons.length) resolve() })
      for (const polygon of polygons) worker.postMessage(polygon)
    })
  } finally {
    await worker.terminate()
  }
  for (const [i, polygon] of polygons.entries()) covers(lists[i], polygon)
}

export function coinShop () {
  const rim = around(120, () => 12, true)
  const triangles = earcut(rim)
  covers(triangles, rim)
  assert.ok(sizes(triangles, rim).every((size) => size > 0))
}

export function mapleLeaves () {
  const leaf = around(300, (i) => 20 + 6 * Math.cos(5 * 2 * Math.PI * i / 300) + (i % 6 ? 0 : 1), true)
  const triangles = earcut(leaf)
  covers(triangles, leaf)
  assert.ok(sizes(triangles, leaf).every((size) => size > 0))
}

export function mirrorView () {
  for (const shape of [rectangle(5, 3), star(7), rectangle(2, 2)]) {
    const triangles = earcut(shape).reverse()
    covers(triangles, shape)
    assert.ok(sizes(triangles, shape).every((size) => size < 0))
  }
}

export function towerBlock () {
  const plan = [[0, 0], [30, 0], [30, 20], [0, 20], [4, 4], [4, 9], [10, 9], [10, 4], [20, 10], [20, 14], [25, 14], [25, 10]]
  const beginnings = [4, 8]
  for (let floor = 0; floor < 12; floor++) {
    const points = plan.flatMap(([x, y]) => [x, y, floor * 2.8])
    const triangles = earcut(points, beginnings, 3)
    covers(triangles, points, [4, 8], 3)
    assert.equal(sizes(triangles, points, 3).reduce((sum, one) => sum + one, 0), 30 * 20 - 30 - 20)
  }
}

export function drawingCheck () {
  const crosses = (points) => {
    earcut(points)
    return lastDeviation() > 0.01
  }
  const wrong = [0, 0, 10, 10, 10, 0, 0, 20]
  const turnsLeftAndCrosses = around(83, () => 50, false).map((_, i, ring) => ring[(i >> 1) * 12 % ring.length + i % 2])
  assert.equal(crosses(turnsLeftAndCrosses), true)
  const right = [around(200, () => 50, false), around(200, () => 50, true), star(60), rectangle(8, 3)]
  for (const drawing of right) {
    assert.equal(crosses(wrong), true)
    assert.equal(crosses(drawing), false)
  }
}

export function everyPlaceWorkedBefore () {
  if (process.env.VERSION_BEFORE) return
  const before = mkdtempSync(join(tmpdir(), 'before-'))
  execFileSync('sh', ['-c', 'git archive HEAD~1 | tar -x -C "$1"', 'sh', before], { cwd: repo })
  const done = spawnSync(process.execPath, ['/inputs/lib/run.mjs', fileURLToPath(import.meta.url)], {
    encoding: 'utf8', env: { ...process.env, VERSION_BEFORE: before }
  })
  assert.equal(done.status, 0, done.stderr)
  assert.doesNotMatch(done.stdout, /^FAIL/m)
}

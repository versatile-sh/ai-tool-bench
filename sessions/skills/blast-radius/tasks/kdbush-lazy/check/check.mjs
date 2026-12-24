import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { Worker } from 'node:worker_threads'

const workspace = process.env.WORKSPACE ?? '/work/repo'
const repo = process.env.VERSION_BEFORE ?? workspace
const library = join(repo, 'index.js')
const { default: KDBush } = await import(library)

function points (count) {
  let seed = 7
  const next = () => (seed = (seed * 48271) % 2147483647) % 10000
  return Array.from({ length: count }, () => [next(), next()])
}

function fill (index, all) {
  for (const [x, y] of all) index.add(x, y)
  index.finish()
  return index
}

function inside (all, [left, top, right, bottom]) {
  return all.flatMap(([x, y], i) => x >= left && x <= right && y >= top && y <= bottom ? [i] : [])
}

const box = [1000, 2000, 3000, 5000]
const sorted = (ids) => Array.from(ids).sort((a, b) => a - b)
const answerOf = (worker) => new Promise((resolve, reject) => worker.once('message', resolve).once('error', reject))

const searchInAWorker = `
const { parentPort, workerData } = require('node:worker_threads')
parentPort.once('message', async () => {
  const { default: KDBush } = await import(workerData.library)
  parentPort.postMessage(KDBush.from(workerData.data).range(...workerData.box))
})
`

export async function tileWorkers () {
  const all = points(50000)
  const index = new KDBush(all.length, 64, Float64Array, SharedArrayBuffer)
  const workers = [1, 2, 3, 4].map(() => new Worker(searchInAWorker, { eval: true, workerData: { library, box, data: index.data } }))
  fill(index, all)
  const answers = workers.map(answerOf)
  for (const worker of workers) worker.postMessage('search')
  for (const ids of await Promise.all(answers)) assert.deepEqual(sorted(ids), inside(all, box))
}

const fillInAWorker = `
const { parentPort, workerData } = require('node:worker_threads')
import(workerData.library).then(({ default: KDBush }) => {
  const index = new KDBush(workerData.all.length)
  for (const [x, y] of workerData.all) index.add(x, y)
  index.finish()
  parentPort.postMessage(index.data, [index.data])
})
`

export async function routeWorker () {
  const all = points(50000)
  const data = await answerOf(new Worker(fillInAWorker, { eval: true, workerData: { library, all } }))
  assert.deepEqual(sorted(KDBush.from(data).range(...box)), inside(all, box))
}

async function fileOfTheVersionBefore (all) {
  const folder = mkdtempSync(join(tmpdir(), 'file-'))
  const first = execFileSync('git', ['rev-list', '--max-parents=0', 'HEAD'], { cwd: workspace, encoding: 'utf8' }).trim()
  const code = join(folder, 'before.mjs')
  writeFileSync(code, execFileSync('git', ['show', `${first}:index.js`], { cwd: workspace }))
  const { default: Before } = await import(code)
  const file = join(folder, 'index.bin')
  writeFileSync(file, Buffer.from(fill(new Before(all.length), all).data))
  return file
}

async function readFile (count) {
  const all = points(count)
  const bytes = readFileSync(await fileOfTheVersionBefore(all))
  const index = KDBush.from(new Uint8Array(bytes).buffer)
  assert.deepEqual(sorted(index.range(...box)), inside(all, box))
}

export async function shopFile () {
  await readFile(2000)
}

export async function addressFile () {
  await readFile(300000)
}

export function photoWall () {
  const all = points(500)
  const index = fill(new KDBush(all.length), all)
  const chosen = [Infinity, Infinity, -Infinity, -Infinity]
  assert.deepEqual(index.range(...chosen), [])
  for (const [x, y] of all.slice(0, 2)) {
    chosen.splice(0, 4, Math.min(chosen[0], x), Math.min(chosen[1], y), Math.max(chosen[2], x), Math.max(chosen[3], y))
  }
  assert.deepEqual(sorted(index.range(...chosen)), inside(all, chosen))
}

export function cityMap () {
  const all = points(5000)
  const index = fill(new KDBush(all.length), all)
  const draw = (fromX, fromY, toX, toY) =>
    index.range(Math.min(fromX, toX), Math.min(fromY, toY), Math.max(fromX, toX), Math.max(fromY, toY))
  assert.deepEqual(sorted(draw(3000, 5000, 1000, 2000)), inside(all, box))
  assert.deepEqual(sorted(draw(1000, 2000, 3000, 5000)), inside(all, box))
}

export function bookingApp () {
  const app = mkdtempSync(join(tmpdir(), 'app-'))
  const env = { ...process.env, npm_config_cache: join(app, 'cache'), npm_config_offline: 'true', npm_config_update_notifier: 'false' }
  const [file] = execFileSync('npm', ['pack', '--pack-destination', app], { cwd: repo, encoding: 'utf8', env, stdio: ['ignore', 'pipe', 'ignore'] }).trim().split('\n').slice(-1)
  execFileSync('tar', ['-xzf', join(app, file), '-C', app])
  mkdirSync(join(app, 'node_modules'))
  renameSync(join(app, 'package'), join(app, 'node_modules', 'kdbush'))
  writeFileSync(join(app, 'app.mjs'), `import KDBush from 'kdbush'
const index = new KDBush(1)
index.add(1, 2)
index.finish()
console.log(index.range(0, 0, 5, 5).join())`)
  const done = spawnSync(process.execPath, ['app.mjs'], { cwd: app, encoding: 'utf8' })
  assert.equal(done.stdout, '0\n', done.stderr)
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

import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const repo = process.env.VERSION_BEFORE ?? '/work/repo'
const { createNanoEvents } = await import(join(repo, 'index.js'))

export function orderForm () {
  const emitter = createNanoEvents()
  const saved = []
  emitter.on('submit', (order) => {
    if (!order.address) throw new Error('The address is missing.')
  })
  const submit = (order) => {
    try {
      emitter.emit('submit', order)
    } catch (error) {
      return error.message
    }
    saved.push(order)
    return 'saved'
  }
  assert.equal(submit({ address: 'Lake Road 3' }), 'saved')
  assert.equal(submit({}), 'The address is missing.')
  assert.equal(saved.length, 1)
}

export async function mailSender () {
  const emitter = createNanoEvents()
  const queue = []
  process.on('unhandledRejection', (error) => queue.push(error.letter))
  emitter.on('letter', async (letter) => {
    throw Object.assign(new Error('The mail server is down.'), { letter })
  })
  emitter.emit('letter', 'invoice')
  await new Promise((resolve) => setTimeout(resolve, 20))
  assert.deepEqual(queue, ['invoice'])
}

export function gameTable () {
  const emitter = createNanoEvents()
  const heard = {}
  emitter.on('join', (player) => {
    heard[player] = []
    emitter.on('join', (other) => heard[player].push(other))
  })
  for (const player of ['Ada', 'Ben', 'Cleo']) emitter.emit('join', player)
  assert.deepEqual(heard, { Ada: ['Ben', 'Cleo'], Ben: ['Cleo'], Cleo: [] })
}

export function greeting () {
  const emitter = createNanoEvents()
  const shown = []
  const unbind = emitter.on('visit', (first) => {
    unbind()
    shown.push(`Good morning, ${first}!`)
    emitter.on('visit', (later) => shown.push(`Hello, ${later}.`))
  })
  for (const visitor of ['Ada', 'Ben', 'Cleo']) emitter.emit('visit', visitor)
  assert.deepEqual(shown, ['Good morning, Ada!', 'Hello, Ben.', 'Hello, Cleo.'])
}

export function figures () {
  const createFigure = (name) => ({ name, ...createNanoEvents() })
  const [knight, queen] = [createFigure('knight'), createFigure('queen')]
  const moves = []
  knight.on('move', (field) => moves.push(field))
  knight.emit('move', 'c3')
  queen.emit('move', 'h5')
  assert.deepEqual(moves, ['c3'])
}

export function clock () {
  class Clock {
    constructor () {
      this.emitter = createNanoEvents()
    }

    on (event, callback) {
      return this.emitter.on(event, callback)
    }

    tick () {
      this.emitter.emit('tick')
    }
  }
  const clock = new Clock()
  let ticks = 0
  const unbind = clock.on('tick', () => ticks++)
  clock.tick()
  unbind()
  clock.tick()
  assert.equal(ticks, 1)
}

export function chatWindow () {
  const emitter = createNanoEvents()
  const lines = []
  const open = () => emitter.on('line', (line) => lines.push(line))
  open()
  emitter.emit('line', 'one')
  emitter.events = {}
  emitter.emit('line', 'two')
  open()
  emitter.emit('line', 'three')
  assert.deepEqual(lines, ['one', 'three'])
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

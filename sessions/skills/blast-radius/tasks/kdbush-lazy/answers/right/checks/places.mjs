import { deepStrictEqual } from 'node:assert'
import { execFileSync } from 'node:child_process'
import KDBush from '../index.js'

const places = {
  'tile-workers' () {
    const index = new KDBush(1000, 64, Float64Array, SharedArrayBuffer)
    const shared = index.data
    for (let i = 0; i < 1000; i++) index.add((i * 37) % 1000, (i * 91) % 1000)
    index.finish()
    deepStrictEqual(KDBush.from(shared).range(0, 0, 999, 100).length, 101)
  },
  async 'shop-file' () {
    const code = execFileSync('git', ['show', 'HEAD~1:index.js'], { encoding: 'utf8' })
    const { default: Old } = await import('data:text/javascript,' + encodeURIComponent(code))
    const old = new Old(2000)
    for (let i = 0; i < 2000; i++) old.add(i, 2 * i)
    old.finish()
    deepStrictEqual(KDBush.from(old.data).within(1234, 2468, 0.5), [1234])
  },
  'photo-wall' () {
    const index = new KDBush(3)
    for (let i = 0; i < 3; i++) index.add(i, i)
    index.finish()
    deepStrictEqual(index.range(Infinity, Infinity, -Infinity, -Infinity), [])
  }
}

await places[process.argv[2]]()

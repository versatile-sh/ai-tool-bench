import { afterAll, describe, expect, mock, test } from 'bun:test'
import * as files from 'node:fs'

const real = { ...files }
const watchers: files.FSWatcher[] = []

describe('the watcher of the data', () => {
  const quiet = console.warn

  afterAll(async () => {
    console.warn = quiet
    for (const watcher of watchers) watcher.close()
    await mock.module('node:fs', () => real)
  })

  test('says when the system stops telling, instead of ending the program', async () => {
    console.warn = () => {}
    await mock.module('node:fs', () =>
      Object.assign(
        { ...real },
        {
          watch: (...given: Parameters<typeof files.watch>): files.FSWatcher => {
            const watcher = Reflect.apply(real.watch, undefined, given)
            watchers.push(watcher)
            return watcher
          },
        },
      ),
    )
    const { watching }: typeof import('./watching.server.ts') = await import(
      `./watching.server.ts?${Date.now()}`
    )
    let lost = 0
    const told = watching(import.meta.dir, [{ path: '.' }], { changed: () => {}, lost: () => lost++ })
    expect(told).toBe(true)
    watchers[0]?.emit('error', new Error('gone'))
    expect(lost).toBe(1)
  })
})

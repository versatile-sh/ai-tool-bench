import { afterAll, beforeAll, describe, expect, mock, test } from 'bun:test'
import * as files from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { invented } from '../machine/invented.ts'
import { suites } from '../suites.ts'

const READERS = ['existsSync', 'readdirSync', 'readFileSync', 'statSync'] as const
const real = { ...files }
const FILES = {
  'docs/METHOD.md': '# How we measure\n',
  ...invented({
    id: 'toon-json',
    wanted: [9],
    sides: [
      { name: 'raw', role: 'baseline', values: [100] },
      { name: 'toon', role: 'candidate', values: [80] },
    ],
  }),
}

/** Waits for the system to tell of a change, at most a few seconds. */
async function until(done: () => boolean, tries = 100): Promise<void> {
  if (done() || tries === 0) return
  await Bun.sleep(50)
  await until(done, tries - 1)
}

describe('the data of the site', () => {
  const root = real.mkdtempSync(join(tmpdir(), 'bench-data-'))
  const result = join(root, 'results/toon-json.json')
  const before = process.env['BENCH_DATA']
  let calls = 0
  let store: typeof import('./store.server.ts')

  beforeAll(async () => {
    for (const [path, text] of Object.entries(FILES)) {
      real.mkdirSync(dirname(join(root, path)), { recursive: true })
      real.writeFileSync(join(root, path), text)
    }
    process.env['BENCH_DATA'] = root
    await mock.module('node:fs', () =>
      Object.assign(
        { ...real },
        Object.fromEntries(
          READERS.map((name) => [
            name,
            (...given: unknown[]): unknown => {
              calls++
              return Reflect.apply(real[name], undefined, given)
            },
          ]),
        ),
      ),
    )
    store = await import(`./store.server.ts?${Date.now()}`)
  })

  afterAll(async () => {
    if (before === undefined) delete process.env['BENCH_DATA']
    else process.env['BENCH_DATA'] = before
    await mock.module('node:fs', () => real)
    real.rmSync(root, { recursive: true })
  })

  test('is read once and not looked at again while nothing changes', () => {
    const version = store.dataVersion(0)
    const read = calls
    expect(read).toBeGreaterThan(0)
    for (let hour = 1; hour <= 24; hour++) expect(store.dataVersion(hour * 3_600_000)).toBe(version)
    for (const suite of suites)
      expect(store.suiteData(suite).cases.map(({ id }) => id)).toEqual(['toon-json'])
    expect(calls).toBe(read)
  })

  test('has another version after a result changes, and the same one when it is put back', async () => {
    const version = store.dataVersion()
    const text = real.readFileSync(result, 'utf8')
    real.writeFileSync(result, text.replace('"toon-json"', '"toon-json-again"'))
    await until(() => store.dataVersion() !== version)
    expect(store.dataVersion()).not.toBe(version)
    real.writeFileSync(result, text)
    await until(() => store.dataVersion() === version)
    expect(store.dataVersion()).toBe(version)
  })

  test('leaves out a case that is still a draft', () => {
    const declared = real.readFileSync(join(root, 'cases/toon-json/case.toml'), 'utf8')
    for (const [name, first] of [
      ['a-draft', 'draft = true'],
      ['no-draft', 'draft = false'],
    ] as const) {
      real.mkdirSync(join(root, 'cases', name))
      real.writeFileSync(join(root, 'cases', name, 'case.toml'), `${first}\n${declared}`)
    }
    const suite = suites.find(({ cases }) => cases === 'cases')!

    expect(store.caseFiles(suite).map(([id]) => id)).toEqual(['no-draft', 'toon-json'])
  })
})

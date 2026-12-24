import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import { nameFinder } from './names.ts'
import { trial } from './trial.ts'

/** Each check is a program of its own, also while other work keeps the computer busy. */
setDefaultTimeout(120_000)

const NAMES = '# Nobody has to know why.\n\nZora Nobody\n  ada example\n'

describe('a name that no page may hold', () => {
  test('is found as a whole word, by the line that it stands in', () => {
    const lineOf = nameFinder(`${NAMES}a.b (c)\n`)
    expect(lineOf('<p>By Ada Example, 2026</p>')).toBe(4)
    expect(lineOf('x a.b (c) y')).toBe(5)
    for (const page of ['', 'Ada Examples', 'Ada', 'a-b (c)', 'Nobody has to know why.'])
      expect(lineOf(page)).toBeUndefined()
  })

  test('has to be given: a list without a name would look like a check', () => {
    expect(() => nameFinder('# Nothing yet\n\n')).toThrow('no name')
  })
})

describe('the check of every page', () => {
  const script = join(import.meta.dir, '../../scripts/check-pages.ts')
  const { begin, end } = trial({ 'names.txt': NAMES, 'others.txt': 'Zora Nobody\n', 'none.txt': '\n' })
  const server = Bun.serve({
    port: 0,
    hostname: '127.0.0.1',
    fetch: () => new Response('<main>By Ada Example</main>', { headers: { 'content-type': 'text/html' } }),
  })
  beforeAll(begin)
  afterAll(async () => {
    end()
    await server.stop(true)
  })

  async function checked(names?: string): Promise<{ code: number; said: string }> {
    const env = { ...process.env, BENCH_NAMES: names && join(dataRoot(), names) }
    const run = Bun.spawn([process.execPath, script, server.url.href], {
      env,
      stdout: 'pipe',
      stderr: 'pipe',
    })
    const said = await Promise.all([new Response(run.stdout).text(), new Response(run.stderr).text()])
    return { code: await run.exited, said: said.join('') }
  }

  test('fails when a page holds one of the names, and does not repeat the name', async () => {
    const { code, said } = await checked('names.txt')
    expect(said).toContain('/ holds the name in line 4 of the file in BENCH_NAMES')
    expect(said).not.toMatch(/ada example/i)
    expect(code).toBe(1)
  })

  test('passes when no page holds one', async () => {
    expect(await checked('others.txt')).toMatchObject({ code: 0 })
  })

  test('checks the rest without a list and says nothing about it', async () => {
    const { code, said } = await checked()
    expect(said).toMatch(/^\d+ addresses, 0 results of ours, 0 broken\n$/)
    expect(code).toBe(0)
  })

  test.each(['missing.txt', 'none.txt'])('never passes with a list that it cannot use: %s', async (name) => {
    expect((await checked(name)).code).toBeGreaterThan(0)
  })
})

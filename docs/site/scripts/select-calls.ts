import { execFileSync } from 'node:child_process'
import { writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import { list, obj, text } from '../src/data/parse.ts'

const COPY = join(import.meta.dir, '../src/data/select-calls.json')

/** Where our own flavours have their source, by its address or by the word for it in a unit file; every other source is a tool of somebody else. */
const OWN = ['https://github.com/versatile-sh/setsuzoku/', '{release}', '{source}']

const [clone, released, name = 'origin/main'] = process.argv.slice(2)
if (!clone || !released)
  throw new Error(
    'Give a clone of our program: bun scripts/select-calls.ts CLONE RELEASED_TAG [COMMIT_OR_TREE]',
  )

const git = (...words: string[]): string => execFileSync('git', ['-C', clone, ...words], { encoding: 'utf8' })

const from = git('rev-parse', '--verify', name).trim()
/** A tree that no commit holds yet has no address that others can open. */
const commit =
  git('cat-file', '-t', from).trim() === 'tree' ? undefined : git('rev-parse', `${from}^{commit}`).trim()
const read = (path: string, at = from): string => git('show', `${at}:${path}`)

const units = git('ls-tree', '--name-only', from, 'units/')
  .split('\n')
  .filter((path) => path.endsWith('.toml'))

/** What each function of the program stands in for, and the test that measured it. */
const functions = units.flatMap((path) => {
  const unit = obj(parse(read(path)))
  const id = text(unit['unit'])
  const source = text(obj(unit['source'])['url'])
  const ours = source === undefined || OWN.some((start) => source.startsWith(start))
  return list(unit['function']).map((value): [string, object] => {
    const call = obj(value)
    const { test, side, kind, plain } = obj(call['measured'])
    const [ending] = list(call['endings'])
    const typed = list(call['command']).flatMap((word) => text(word) ?? [])
    return [
      `${id}.${text(call['name'])}`,
      {
        tool: ours ? undefined : id,
        ours: ours || undefined,
        plain,
        typed: typed.join(' ') || undefined,
        ending,
        pasted: call['way'] === 'paste' || undefined,
        test,
        side,
        kind,
      },
    ]
  })
})

const today = JSON.parse(read('tables/today.json'))

/** The state of every call in one version of the table. */
const statesIn = (table: { states: unknown }): Map<string | undefined, string | undefined> =>
  new Map(
    list(table.states).flatMap((state) =>
      list(obj(state)['entries']).map(
        (entry) => [text(obj(entry)['id']), text(obj(state)['state'])] as const,
      ),
    ),
  )

const ids = statesIn(today)
const before = statesIn(JSON.parse(read('tables/today.json', released)))

/** The functions that the released version does not have, or does not use although this one does. */
const next = functions.flatMap(([id]) => {
  const state = ids.get(id)
  const used = state === 'On' || state === 'Asks you first'
  return !before.has(id) || (used && before.get(id) !== state) ? [id] : []
})

/** What was tested and has no function in the program, by the name that the table gives it in one of its columns. */
const others = read('tables/today.tsv')
  .split('\n')
  .flatMap((line): [string, object][] => {
    const [row = '', measured = '', ...columns] = line.split('\t')
    if (!['sentence', 'tested'].includes(row)) return []
    const [test, side] = measured.split(/\.(.*)/)
    const id = [measured, ...columns].find((column) => ids.has(column)) ?? measured
    const [, named = ''] = columns
    const [tool] = named.split(' ')
    return [[id, { tool: row === 'tested' ? tool : undefined, test, side }]]
  })

/** The ways that one command of the program turns on or asks about. */
const start = read('tables/start.tsv')
  .split('\n')
  .flatMap((line) => (line.startsWith('way\t') ? line.split('\t').slice(1) : []))

const upcoming = `v${text(obj(obj(parse(read('Cargo.toml')))['package'])['version'])}`

const copy = {
  commit,
  released,
  upcoming,
  next,
  start,
  today,
  facts: Object.fromEntries([...functions, ...others]),
}
writeFileSync(COPY, `${JSON.stringify(copy, null, 2)}\n`)
console.log(`${COPY} is the table of ${from}. Now run: bun test src/data/select.test.ts`)

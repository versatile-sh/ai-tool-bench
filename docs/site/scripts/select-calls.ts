import { execFileSync } from 'node:child_process'
import { writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import { list, obj, text } from '../src/data/parse.ts'

const COPY = join(import.meta.dir, '../src/data/select-calls.json')

/** Where our own flavours have their source; every other source is a tool of somebody else. */
const OWN = 'https://github.com/versatile-sh/setsuzoku/'

const [clone, name = 'origin/main'] = process.argv.slice(2)
if (!clone) throw new Error('Give a clone of our program: bun scripts/select-calls.ts CLONE [COMMIT]')

const git = (...words: string[]): string => execFileSync('git', ['-C', clone, ...words], { encoding: 'utf8' })

const commit = git('rev-parse', '--verify', `${name}^{commit}`).trim()
const read = (path: string): string => git('show', `${commit}:${path}`)

const units = git('ls-tree', '--name-only', commit, 'units/')
  .split('\n')
  .filter((path) => path.endsWith('.toml'))

/** What each function of the program stands in for, and the test that measured it. */
const functions = units.flatMap((path) => {
  const unit = obj(parse(read(path)))
  const id = text(unit['unit'])
  const source = text(obj(unit['source'])['url'])
  const ours = source === undefined || source.startsWith(OWN)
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
const ids = new Set(
  list(today.states).flatMap((state) => list(obj(state)['entries']).map((entry) => text(obj(entry)['id']))),
)

/** What was tested and has no function in the program, by the name that the table gives it in one of its columns. */
const others = read('tables/today.tsv')
  .split('\n')
  .flatMap((line): [string, object][] => {
    const [row = '', measured = '', ...columns] = line.split('\t')
    if (!['sentence', 'tested'].includes(row)) return []
    const [test, side] = measured.split(/\.(.*)/)
    const id = [measured, ...columns].find((column) => ids.has(column)) ?? measured
    return [[id, { tool: row === 'tested' ? id.split(' ')[0] : undefined, test, side }]]
  })

const copy = { commit, today, facts: Object.fromEntries([...functions, ...others]) }
writeFileSync(COPY, `${JSON.stringify(copy, null, 2)}\n`)
console.log(`${COPY} is the table of ${commit}. Now run: bun test src/data/select.test.ts`)

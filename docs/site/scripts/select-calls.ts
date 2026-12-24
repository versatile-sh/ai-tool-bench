import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import { list, obj, text } from '../src/data/parse.ts'

const [folder] = process.argv.slice(2)
if (!folder) throw new Error('Give the folder with the units of our tool: bun scripts/select-calls.ts UNITS')

const calls = readdirSync(folder)
  .filter((name) => name.endsWith('.toml'))
  .toSorted()
  .flatMap((name) => {
    const unit = obj(parse(readFileSync(join(folder, name), 'utf8')))
    const id = text(unit['unit'])
    return list(unit['function']).map((value) => {
      const call = obj(value)
      const { test, side, plain } = obj(call['measured'])
      const command = list(call['command']).flatMap((word) => text(word) ?? [])
      const [ending] = list(call['endings'])
      return {
        call: `${id}.${text(call['name'])}`,
        tool: plain === undefined ? id : undefined,
        plain,
        typed: command.join(' ') || undefined,
        ending,
        test,
        side,
      }
    })
  })

console.log(JSON.stringify(calls, null, 2))

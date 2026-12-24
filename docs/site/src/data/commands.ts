import type { Item } from './model.ts'

/** The last command of a line, after the steps that only set the scene such as `cd` into the folder. */
const lastOf = (line: string): string[] =>
  line
    .split(' && ')
    .at(-1)!
    .replaceAll(/"[^"]*"|'[^']*'/g, 'X')
    .replaceAll(/ -n \d+/g, '')
    .split(/\s+/)
    .filter(Boolean)

/** The program, its git subcommand and its options; an option keeps its name and loses its value. */
function shapeOf(line: string): string[] {
  const [program = '', ...rest] = lastOf(line)
  const sub = program === 'git' ? rest.shift() : undefined
  if (sub === 'grep') return ['git', 'grep', ...rest.filter(isOption).map(nameOf)]
  const options = rest.filter(isOption).map(nameOf)
  return sub ? [program, sub, ...options] : [program, ...options]
}

/** An option of a command; "--" only ends the options of one call, and a count such as "-5" is a value. */
const isOption = (word: string): boolean => word.startsWith('-') && word !== '--' && !/^-\d+$/.test(word)
const nameOf = (word: string): string => word.split('=')[0] ?? word

const count = (list: string[]): Map<string, number> =>
  list.reduce((all, one) => all.set(one, (all.get(one) ?? 0) + 1), new Map<string, number>())

const linesOf = (items: Pick<Item, 'commands'>[], arm: string): string[] =>
  items.flatMap(({ commands }) => commands[arm] ?? [])

/** The command that every example runs, without its files: "git status", "wc -l". */
export function commandOf(items: Pick<Item, 'commands'>[], arm: string): string | undefined {
  const [first, ...others] = linesOf(items, arm).map(shapeOf)
  if (!first) return undefined
  const shared = first.filter((word, at) => at === 0 || others.every((other) => other.includes(word)))
  return shared.join(' ')
}

/**
 * The plain command with the option that an experienced developer would add, the most common one among the examples
 * where it differs; nothing where no example differs.
 */
export function flagOf(items: Pick<Item, 'commands'>[], base: string, flags: string): string | undefined {
  const changed = items.filter(({ commands }) => {
    const [plain, other] = [commands[base], commands[flags]]
    return other !== undefined && plain !== undefined && lastOf(plain).join(' ') !== lastOf(other).join(' ')
  })
  const shapes = changed.map(({ commands }) => {
    const own = shapeOf(commands[flags]!)
    const plain = shapeOf(commands[base]!)
    const added = own.filter((word) => !plain.includes(word))
    const same = own[0] === plain[0] && own[1] === plain[1]
    const shape = same && added.length > 0 ? [...own.slice(0, own[0] === 'git' ? 2 : 1), ...added] : own
    const piped = / < [^<]*$/.test(commands[flags]!) ? [...shape, '< file'] : shape
    return { line: piped.join(' '), differs: added.length > 0 || piped !== shape }
  })
  const lines = shapes.some(({ differs }) => differs) ? shapes.filter(({ differs }) => differs) : shapes
  return [...count(lines.map(({ line }) => line))].toSorted((a, b) => b[1] - a[1])[0]?.[0]
}

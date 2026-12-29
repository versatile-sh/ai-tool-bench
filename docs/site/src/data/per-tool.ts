type Raw = Record<string, unknown>

const isRaw = (value: unknown): value is Raw =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const rawOf = (value: unknown): Raw => (isRaw(value) ? value : {})
const listOf = (value: unknown): unknown[] => (Array.isArray(value) ? value : [])
const textOf = (value: unknown): string => (typeof value === 'string' ? value : '')

const onlySides = (bySide: unknown, kept: Set<string>): Raw =>
  Object.fromEntries(Object.entries(rawOf(bySide)).filter(([side]) => kept.has(side)))

const onlySidesEach = (byName: unknown, kept: Set<string>): Raw =>
  Object.fromEntries(Object.entries(rawOf(byName)).map(([name, bySide]) => [name, onlySides(bySide, kept)]))

/** The limits list sessions by side, such as "rtk 1, caveman 2"; only the sides that are kept stay in such a list. */
const countsOf = (limits: string, kept: Set<string>): string =>
  limits.replace(/ [^.:]+: ((?:[\w-]+ \d+, )*[\w-]+ \d+)\.(?=\s|$)/g, (sentence, list: string) => {
    const own = list.split(', ').filter((entry) => kept.has(entry.split(' ')[0] ?? ''))
    if (own.length === 0) return ''
    return sentence.replace(list, own.join(', '))
  })

const nameOf = (arm: Raw): string => textOf(arm['name'])

const names = (sentence: string, tools: string[]): boolean =>
  tools.some((tool) => new RegExp(`(?<!/)\\b${tool}\\b(?!/)`).test(sentence))

/** A sentence that names only other tools of the recording says nothing about this one, so it stays out. A path is no name. */
const limitsOf = (limits: string, kept: Set<string>, tools: string[]): string => {
  const others = tools.filter((tool) => !kept.has(tool))
  const own = tools.filter((tool) => kept.has(tool))
  return countsOf(limits, kept)
    .split(/(?<=\.)\s+(?=[A-Z])/)
    .filter((sentence) => names(sentence, own) || !names(sentence, others))
    .join(' ')
}

/** Each run of a job by side; the names of the runs stay as they are. */
const runsOf = (value: unknown, kept: Set<string>): Raw => {
  const runs = rawOf(value)
  return { ...runs, values: onlySidesEach(runs['values'], kept) }
}

const itemOf = (value: unknown, kept: Set<string>): Raw => {
  const item = rawOf(value)
  const facts = rawOf(item['facts'])
  return {
    ...item,
    metrics: onlySidesEach(item['metrics'], kept),
    means: onlySidesEach(item['means'], kept),
    outcomes: onlySidesEach(item['outcomes'], kept),
    ...(item['runs'] === undefined ? {} : { runs: runsOf(item['runs'], kept) }),
    ...(item['facts'] === undefined ? {} : { facts: { ...facts, arms: onlySides(facts['arms'], kept) } }),
  }
}

/** True for a result that says why it counts nowhere, as when another test has the same sessions. No page shows it. */
export const standsApart = (value: unknown): boolean => textOf(rawOf(value)['apart']) !== ''

/**
 * One recorded run can hold several tools. A reader gets one result for each of them, with that tool, the side
 * without it and the controls, and never one tool beside another. Any other result comes back as it is. Where the main
 * tool was compared with guests on purpose, its own result stays whole and each guest gets one beside it, in which
 * the guest leads, also where it was only a simpler way for the main tool.
 */
export function partsOfTools(value: unknown, tools: string[], guests: string[] = []): unknown[] {
  const result = rawOf(value)
  const arms = listOf(result['arms']).map(rawOf)
  const isTool = (arm: Raw) => arm['role'] === 'candidate' && tools.includes(textOf(arm['name']))
  const own = arms.filter(isTool)
  const partOf = (chosen: Raw): Raw => {
    const lead = (entry: Raw, name: string): Raw =>
      name === nameOf(chosen) && entry['role'] === 'control' ? { ...entry, role: 'candidate' } : entry
    const sides = arms
      .filter((arm) => arm['role'] !== 'candidate' || arm === chosen)
      .map((arm) => lead(arm, nameOf(arm)))
    const kept = new Set(sides.map(nameOf))
    return Object.assign({}, result, {
      tool: chosen['name'],
      limits:
        chosen['role'] === 'control'
          ? result['limits']
          : limitsOf(
              textOf(result['limits']),
              kept,
              (guests.length > 0 ? arms.filter((arm) => arm['role'] === 'candidate') : own).map(nameOf),
            ),
      arms: sides,
      standings: listOf(result['standings'])
        .map(rawOf)
        .filter((entry) => kept.has(textOf(entry['arm'])))
        .map((entry) => lead(entry, textOf(entry['arm']))),
      comparisons: listOf(result['comparisons']).filter(
        (entry) => kept.has(textOf(rawOf(entry)['arm'])) && kept.has(textOf(rawOf(entry)['against'])),
      ),
      items: listOf(result['items']).map((entry) => itemOf(entry, kept)),
    })
  }
  if (guests.length > 0) return [value, ...arms.filter((arm) => guests.includes(nameOf(arm))).map(partOf)]
  return own.length < 2 ? [value] : own.map(partOf)
}

import type { Case, Comparison, Paired, Quality } from '../../../src/data/model.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { RollClay } from '../roll.tsx'

/** What a way is: nothing installed, the tool, a simpler way, or something idle that only shows how much is chance. */
export type Role = 'nothing' | 'tool' | 'simpler' | 'idle'

/** The clay of the roll of each way: the tool has the colour of the product, nothing installed is dark, every other way is plain. */
export const CLAY: Record<Role, RollClay> = {
  nothing: 'block',
  tool: 'pigment',
  simpler: undefined,
  idle: undefined,
}

/** One way to do the same jobs. `share` is what all jobs together take, where nothing installed is 100. */
export type Way = {
  arm: string
  role: Role
  share: number
  change: number
  tone?: Tone
  /** What one job takes, on average, in the unit of the measure. */
  each: number
  right?: { passed: number; total: number }
  /** How many fewer came out right than with nothing installed, only where that is proven. */
  fewer?: number
  wait?: number
  /** The named things that this way leaves out of the text, although the jobs still come out right. */
  missing?: Words
}

/** A way that costs less and got fewer right is no gain: its price is yellow, beside the loss in red. */
export const shadeOf = ({ tone, change, fewer, missing }: Way): Tone | undefined =>
  (fewer !== undefined || missing !== undefined) && change < 0 ? 'even' : tone

export type Ways = {
  list: Way[]
  /** The first way, only where it is proven to beat all others that somebody would choose. */
  winner?: string
}

/** The sides that change nothing on purpose. */
const IDLE = new Set(['does-nothing', 'other-note', 'same-length', 'identity'])

/** The names of the ways in the words of a person who installs nothing; other sides keep the name of the site. */
export const WAY_NAMES: Record<string, Words> = {
  'one-sentence': { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
  'does-nothing': { en: 'A tool that does nothing', 'pt-br': 'Uma ferramenta que não faz nada' },
  'other-note': { en: 'A note that does not help', 'pt-br': 'Um aviso que não ajuda' },
  'same-length': { en: 'A note as long, without the map', 'pt-br': 'Um aviso do mesmo tamanho, sem o mapa' },
  'compact-json': { en: 'JSON without spaces', 'pt-br': 'JSON sem espaços' },
  'no-tags': { en: 'Text without tags', 'pt-br': 'Texto sem tags' },
  'no-indent': { en: 'The file without indentation', 'pt-br': 'O arquivo sem indentação' },
  'no-indent-command': { en: 'The file without indentation', 'pt-br': 'O arquivo sem indentação' },
  'grep-definitions': { en: 'A search with grep', 'pt-br': 'Uma busca com grep' },
  'cat-packed': { en: 'The files joined by cat', 'pt-br': 'Os arquivos juntados pelo cat' },
  'git-diff-no-context': {
    en: 'git diff without the lines around',
    'pt-br': 'git diff sem as linhas em volta',
  },
}

export const NOTHING: Words = { en: 'Nothing installed', 'pt-br': 'Sem instalar nada' }

export type Asked = {
  /** The side without anything installed, and the side of the tool. */
  base: string
  tool: string
  /** What decides: the price of a job, or the length of a text. */
  metric: string
  /** The time that the pages of the test show. */
  time?: string
  /** The check that says whether a job came out right. */
  check?: string
  /** The colour that the page of the test gives a side. */
  toneOf: (arm: string) => Tone
}

const between = ({ comparisons }: Pick<Case, 'comparisons'>, arm: string, against: string) =>
  comparisons.find((one) => one.arm === arm && one.against === against)

/** Whether the first side is proven to take less than the second one, whichever way they were compared. */
export function beats(entry: Pick<Case, 'comparisons'>, metric: string, arm: string, other: string): boolean {
  return (
    between(entry, arm, other)?.metrics[metric]?.verdict === 'improves' ||
    between(entry, other, arm)?.metrics[metric]?.verdict === 'worsens'
  )
}

const mean = (pair: Paired | undefined, side: 'referenceTotal' | 'candidateTotal'): number | undefined =>
  pair?.[side] === undefined || !pair.n ? undefined : pair[side] / pair.n

const checkIn = ({ outcomes }: Comparison, name?: string): Quality | undefined =>
  outcomes.find((one) => one.name === name) ?? outcomes[0]

/** Whether a check says that the work stayed as good. Without a check nobody can say so, and nothing speaks against it. */
const holds = (check: Quality | undefined): boolean =>
  !check || check.verdict === 'held' || check.verdict === 'better'

function wayOf(
  found: Comparison,
  side: 'reference' | 'candidate',
  asked: Asked,
): Omit<Way, 'role'> | undefined {
  const pair = found.metrics[asked.metric]
  const [reference, own] = [mean(pair, 'referenceTotal'), mean(pair, `${side}Total`)]
  if (!reference || own === undefined) return undefined
  const share = (100 * own) / reference
  const arm = side === 'reference' ? found.against : found.arm
  const check = checkIn(found, asked.check)
  const right = check?.silent ? undefined : check?.[side]
  const worse = side === 'candidate' && check?.verdict === 'worse'
  return {
    arm,
    share,
    change: share - 100,
    tone: side === 'reference' ? undefined : asked.toneOf(arm),
    each: own,
    right: right && { passed: right.passed, total: right.total },
    ...(worse && { fewer: check.reference.passed - check.candidate.passed }),
    wait: asked.time ? mean(found.metrics[asked.time], `${side}Total`) : undefined,
  }
}

/**
 * The first way, when it is proven to take less than each other one. Nothing installed has to prove nothing against a
 * side that is idle on purpose; whatever somebody would have to add has to beat that one as well, with its quality held.
 */
export function winnerOf(
  list: Way[],
  proven: (arm: string, other: string) => boolean,
  doubtful: string[] = [],
) {
  const [first, ...others] = list
  if (!first || others.length === 0 || doubtful.includes(first.arm)) return undefined
  const rivals = first.role === 'nothing' ? others.filter(({ role }) => role !== 'idle') : others
  return rivals.length > 0 && rivals.every(({ arm }) => proven(first.arm, arm)) ? first.arm : undefined
}

/**
 * Every way that did the same jobs, the one that takes least first; one with fewer right answers comes last and never wins.
 * A way that beats nothing installed also beats a way that loses to it, without a comparison of the two.
 */
export function waysOf(entry: Pick<Case, 'comparisons'>, asked: Asked): Ways {
  const against = entry.comparisons.filter((one) => one.against === asked.base)
  const main = against.find((one) => one.arm === asked.tool) ?? against[0]
  const nothing = main && wayOf(main, 'reference', asked)
  if (!nothing) return { list: [] }
  const others = against.flatMap((found): Way[] => {
    const way = wayOf(found, 'candidate', asked)
    const role = found.arm === asked.tool ? 'tool' : IDLE.has(found.arm) ? 'idle' : 'simpler'
    return way ? [{ ...way, role }] : []
  })
  const list = [{ ...nothing, role: 'nothing' as const }, ...others].toSorted(
    (a, b) => Number(a.fewer !== undefined) - Number(b.fewer !== undefined) || a.share - b.share,
  )
  const contenders = list.filter(({ fewer }) => fewer === undefined)
  const doubtful = against.flatMap((one) => (holds(checkIn(one, asked.check)) ? [] : [one.arm]))
  const direct = (arm: string, other: string) => beats(entry, asked.metric, arm, other)
  const proven = (arm: string, other: string) =>
    direct(arm, other) || (direct(arm, asked.base) && direct(asked.base, other))
  return {
    list,
    winner: winnerOf(contenders, proven, doubtful),
  }
}

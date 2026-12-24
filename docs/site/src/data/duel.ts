import { decimal, memoryOf, percent } from '../format.ts'
import type { LanguageId } from '../languages.ts'
import { MEASURES, type Unit } from './measures.ts'
import type { QualityVerdict, Silence, Verdict } from './model.ts'
import type { MeasureNumbers, SideNumbers } from './numbers.server.ts'
import type { Spread } from './spread.ts'
import type { Words } from './status.ts'

export type Better = 'lower' | 'higher'

export type Mark = 'better' | 'worse' | 'equal'

/** Two values read side by side, the reference first. */
export type Duel = {
  /** Both values with the same scale and the same number of decimals. */
  texts: [string, string]
  marks: [Mark, Mark]
  /** How far the worse value is from the better one, signed: per cent, or points between two shares. */
  gap?: number
  /** What to write beside the worse value: the gap, or the word for equal. */
  note: string
  /** True when the data do not show that the difference is more than chance. */
  chance: boolean
  /** Nobody asked a verdict of this number, so nothing is said about chance. */
  unasked?: boolean
  /** True when the two numbers are too close for a colour. */
  small?: boolean
}

/** A difference below this, in per cent or in points, gets no colour. */
export const SLIGHT = 1

export const isSlight = (difference: number): boolean => Math.abs(difference) < SLIGHT

export const EQUAL: Words = { en: 'equal', 'pt-br': 'igual' }

const POINTS: Words = { en: 'points', 'pt-br': 'pontos' }

type Shape = { prefix: string; suffix: string; scale: number; digits: number }

/** A size below one of its unit gets a second decimal, so that the two values still show their factor. */
const memoryShape = (top: number, least: number) => {
  const shape = memoryOf(top)
  return least > 0 && least * shape.scale < 1 ? { ...shape, digits: 2 } : shape
}

const shapeOf = (language: LanguageId, unit: Unit, values: number[]): Shape => {
  const top = Math.max(0, ...values.map(Math.abs))
  const plain = { prefix: '', suffix: '', scale: 1, digits: 0 }
  const whole = values.every((value) => Number.isInteger(value))
  switch (unit) {
    case 'usd': {
      const fine = top > 0 ? 2 - Math.floor(Math.log10(top)) : 2
      const digits = Math.min(Math.max(fine, 2), 4)
      return { ...plain, prefix: language === 'en' ? '$' : 'US$ ', digits }
    }
    case 'ms':
      return top >= 1000
        ? { ...plain, suffix: ' s', scale: 0.001, digits: 1 }
        : { ...plain, suffix: ' ms', digits: top >= 10 ? 0 : 2 }
    case 'kib':
      return { ...plain, ...memoryShape(top, Math.min(...values.map(Math.abs))) }
    case 'share':
      return { ...plain, digits: 3 }
    default:
      return { ...plain, digits: whole || top >= 100 ? 0 : 1 }
  }
}

/** Values of one measure that are read together: one scale, the same decimals, more only to tell them apart. */
export function amounts(language: LanguageId, metric: string, values: number[]): string[] {
  const shape = shapeOf(language, MEASURES[metric]?.unit ?? 'count', values)
  const write = (digits: number): string[] =>
    values.map((value) => `${shape.prefix}${decimal(language, value * shape.scale, digits)}${shape.suffix}`)
  const apart = new Set(values).size
  for (let digits = shape.digits; digits <= shape.digits + 2; digits++) {
    const texts = write(digits)
    if (new Set(texts).size === apart) return texts
  }
  return write(shape.digits)
}

const signed = (language: LanguageId, value: number): string =>
  new Intl.NumberFormat(language === 'en' ? 'en' : 'pt-BR', {
    maximumFractionDigits: 1,
    signDisplay: 'exceptZero',
  }).format(value)

const proven = (verdict: Verdict | QualityVerdict | Silence | undefined, mark: Mark): boolean =>
  mark === 'better'
    ? verdict === 'improves' || verdict === 'better'
    : verdict === 'worsens' || verdict === 'worse'

const marksOf = (texts: [string, string], values: [number, number], better: Better): [Mark, Mark] => {
  if (texts[0] === texts[1]) return ['equal', 'equal']
  const first = better === 'lower' ? values[0] < values[1] : values[0] > values[1]
  return first ? ['better', 'worse'] : ['worse', 'better']
}

/**
 * Which of two values of a measure is better and by how much. `verdict` is what the data say about the second
 * against the first; without it, or when it points the other way, the difference may be chance.
 */
export function duel(
  language: LanguageId,
  measure: { metric: string; better: Better },
  values: [number, number],
  verdict?: Verdict,
): Duel {
  const [first = '', second = ''] = amounts(language, measure.metric, values)
  const texts: [string, string] = [first, second]
  const marks = marksOf(texts, values, measure.better)
  if (marks[0] === 'equal') return { texts, marks, note: EQUAL[language], chance: false }
  const good = marks[0] === 'better' ? values[0] : values[1]
  const bad = marks[0] === 'better' ? values[1] : values[0]
  const gap = good === 0 ? undefined : ((bad - good) / Math.abs(good)) * 100
  const note =
    gap === undefined
      ? `${bad > good ? '+' : '-'}${amounts(language, measure.metric, [Math.abs(bad - good)])[0] ?? ''}`
      : percent(language, gap)
  const small = gap !== undefined && isSlight(gap)
  return Object.assign(
    { texts, marks, gap, note, chance: !proven(verdict, marks[1]), small },
    verdict === 'no data' && { unasked: true },
  )
}

/** The same for two shares of work done, in per cent: the difference is in points and higher is better. */
export function shareDuel(
  language: LanguageId,
  values: [number, number],
  verdict?: QualityVerdict | Silence,
): Duel {
  const digits = values.every((value) => Number.isInteger(value)) ? 0 : 1
  const texts: [string, string] = [
    `${decimal(language, values[0], digits)}%`,
    `${decimal(language, values[1], digits)}%`,
  ]
  const marks = marksOf(texts, values, 'higher')
  if (marks[0] === 'equal') return { texts, marks, note: EQUAL[language], chance: false }
  const gap = -Math.abs(values[1] - values[0])
  return Object.assign(
    {
      texts,
      marks,
      gap,
      note: `${signed(language, gap)} ${POINTS[language]}`,
      chance: !proven(verdict, marks[1]),
      small: isSlight(gap),
    },
    (verdict === 'not asked' || verdict === 'no verdict') && { unasked: true },
  )
}

export const STATS = ['median', 'mean', 'best', 'worst', 'p25', 'p75', 'p90', 'total'] as const

export type Stat = (typeof STATS)[number]

/** One statistic of a spread; best and worst follow the direction of the measure. */
export const statOf = (spread: Spread, stat: Stat, better: Better): number => {
  if (stat === 'best') return better === 'lower' ? spread.min : spread.max
  if (stat === 'worst') return better === 'lower' ? spread.max : spread.min
  return spread[stat]
}

/**
 * Every statistic of one side against the reference side. The best and the worst are one job each, so their
 * difference is never more than what may be chance.
 */
export function statDuels(
  language: LanguageId,
  measure: MeasureNumbers,
  side: SideNumbers,
): Partial<Record<Stat, Duel>> {
  const base = measure.sides[0]?.spread
  const own = side.spread
  if (!base || !own) return {}
  return Object.fromEntries(
    STATS.map((stat) => {
      const verdict = stat === 'best' || stat === 'worst' ? undefined : side.change?.verdict
      const values: [number, number] = [statOf(base, stat, measure.better), statOf(own, stat, measure.better)]
      return [stat, duel(language, measure, values, verdict)]
    }),
  )
}

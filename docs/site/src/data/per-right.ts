import { percent } from '../format.ts'
import type { LanguageId } from '../languages.ts'
import { amounts, duel, type Mark } from './duel.ts'
import type { Comparison, PerRight, QualityVerdict } from './model.ts'
import type { Words } from './status.ts'

const MEASURE: { key: string; metric: string; name: Words }[] = [
  {
    key: 'tokens',
    metric: 'all tokens',
    name: { en: 'tokens per right result', 'pt-br': 'tokens por resultado certo' },
  },
  {
    key: 'cost',
    metric: 'cost in dollars',
    name: { en: 'cost per right result', 'pt-br': 'custo por resultado certo' },
  },
  {
    key: 'time',
    metric: 'total time in ms',
    name: { en: 'total time per right result', 'pt-br': 'tempo total por resultado certo' },
  },
]

const VERDICT: Record<PerRight['verdict'], Words> = {
  'less per right result': { en: 'less per right result', 'pt-br': 'menos por resultado certo' },
  'more per right result': { en: 'more per right result', 'pt-br': 'mais por resultado certo' },
  'not proven': { en: 'not proven', 'pt-br': 'não comprovado' },
  'too few to tell': { en: 'too few to tell', 'pt-br': 'poucos casos para dizer' },
  'no right result': { en: 'no right result', 'pt-br': 'nenhum resultado certo' },
  'no data': { en: 'no data', 'pt-br': 'sem dados' },
}

const QUALITY: Record<QualityVerdict, Words> = {
  held: { en: 'quality held', 'pt-br': 'a qualidade se manteve' },
  better: { en: 'quality got better', 'pt-br': 'a qualidade melhorou' },
  worse: { en: 'quality got worse', 'pt-br': 'a qualidade piorou' },
  'not proven': { en: 'quality is not proven', 'pt-br': 'não está comprovado que a qualidade é a mesma' },
}

const HELD_ON_THESE: Words = {
  en: 'quality held on these jobs',
  'pt-br': 'manteve a qualidade nestas tarefas',
}

/** One measure of what a right result takes, the reference first. */
export type PerRightRow = {
  key: string
  name: Words
  values: Record<LanguageId, [string, string]>
  marks?: [Mark, Mark]
  change?: Words
  verdict: Words
}

/** The rows of one side against its reference, with the quality verdict that is always shown beside them. */
export type PerRightBlock = {
  rows: PerRightRow[]
  quality?: Words
  /** True when quality is proven to be lost, so the page says that first. */
  lost: boolean
  /** Items left out because one side lacks the measure or the check. */
  dropped: number
}

function rowOf({ key, metric, name }: (typeof MEASURE)[number], value: PerRight): PerRightRow {
  const { reference, candidate, change } = value
  const verdict =
    value.verdict === 'less per right result'
      ? 'improves'
      : value.verdict === 'more per right result'
        ? 'worsens'
        : undefined
  const shown = (language: LanguageId): [string, string] => {
    const alone = (side: number | undefined): string =>
      side === undefined ? VERDICT['no right result'][language] : (amounts(language, metric, [side])[0] ?? '')
    return reference === undefined || candidate === undefined
      ? [alone(reference), alone(candidate)]
      : duel(language, { metric, better: 'lower' }, [reference, candidate], verdict).texts
  }
  const both = reference !== undefined && candidate !== undefined
  return {
    key,
    name,
    values: { en: shown('en'), 'pt-br': shown('pt-br') },
    marks: both ? duel('en', { metric, better: 'lower' }, [reference, candidate], verdict).marks : undefined,
    change:
      change === undefined ? undefined : { en: percent('en', change), 'pt-br': percent('pt-br', change) },
    verdict: VERDICT[value.verdict],
  }
}

/** What one right result takes in one comparison; none while the result does not publish it. */
export function perRightOf(comparison: Comparison | undefined): PerRightBlock | undefined {
  const values = comparison?.perRight
  if (!values) return undefined
  const rows = MEASURE.flatMap((measure) => {
    const value = values[measure.key]
    return value && value.verdict !== 'no data' ? [rowOf(measure, value)] : []
  })
  if (rows.length === 0) return undefined
  const [first] = comparison.outcomes
  const check = first?.verdict
  return {
    rows,
    quality: check === 'held' && first?.general === false ? HELD_ON_THESE : check && QUALITY[check],
    lost: check === 'worse',
    dropped: Math.max(...Object.values(values).map((value) => value.dropped)),
  }
}

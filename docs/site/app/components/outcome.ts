import type { LedgerSide, Line, MetricColumn } from '../../src/data/ledger.ts'

type Translate = (en: string, pt: string) => string

const FACTS = new Set(['information still visible', 'needed lines kept'])

function change(column: MetricColumn, metric: string, less: boolean, t: Translate): string {
  if (column === 'cost') return less ? t('Cheaper', 'Mais barato') : t('More expensive', 'Mais caro')
  if (column === 'lines') return less ? t('Less code', 'Menos código') : t('More code', 'Mais código')
  if (column === 'time') return less ? t('Faster', 'Mais rápido') : t('Slower', 'Mais lento')
  if (metric === 'output tokens')
    return less ? t('Shorter reply', 'Resposta menor') : t('Longer reply', 'Resposta maior')
  return less ? t('Shorter', 'Texto menor') : t('Longer', 'Texto maior')
}

/** What a change did to the work, as it follows the change in one sentence. */
function workOf({ quality, qualityName }: Line, t: Translate): string {
  const facts = FACTS.has(qualityName ?? '')
  if (!quality) return t('but nobody checked the work', 'mas ninguém conferiu o trabalho')
  if (quality.verdict === 'worse')
    return facts
      ? t('but loses facts', 'mas perde fatos')
      : t('but the work got worse', 'mas o trabalho piorou')
  if (quality.verdict === 'held' || quality.verdict === 'better')
    return facts
      ? t('and nothing was lost', 'sem perder nada')
      : t('and the work held up', 'e o trabalho se manteve')
  return t('but the work may be worse', 'mas o trabalho pode ter piorado')
}

function unproven(line: Line, column: MetricColumn, less: string, t: Translate): string {
  if (line.measures[column]?.verdict === 'improves')
    return `${less}, ${workOf(line, t)}. ${t('A simple way does as much', 'Um jeito simples faz o mesmo')}`
  if (column === 'tokens' && line.quality?.verdict === 'worse' && FACTS.has(line.qualityName ?? ''))
    return t('Loses facts, and may not be shorter', 'Perde fatos, e talvez nem encurte')
  if (column === 'tokens') return t('No proven difference in size', 'Sem diferença comprovada no tamanho')
  if (column !== 'cost') return t('No proven difference', 'Sem diferença comprovada')
  return line.measures.time?.verdict === 'improves'
    ? t('Faster, but no proven saving', 'Mais rápido, mas sem economia comprovada')
    : t('No proven saving', 'Nenhuma economia comprovada')
}

function dearer(line: Line, column: MetricColumn, less: string, t: Translate): string {
  if (line.measures[column]?.verdict === 'improves')
    return `${less}, ${workOf(line, t)}. ${t('A simple way cuts more', 'Um jeito simples corta mais')}`
  const more = change(column, line.measures[column]?.metric ?? '', false, t)
  if (line.quality?.verdict === 'worse')
    return FACTS.has(line.qualityName ?? '')
      ? `${more}, ${t('and loses facts', 'e ainda perde fatos')}`
      : `${more}, ${t('and the work got worse', 'e o trabalho piorou')}`
  return column === 'cost' && line.measures.lines?.verdict === 'improves'
    ? t('Less code, but a higher bill', 'Menos código, mas a conta subiu')
    : more
}

/** The result of one test in a few words, built from its state and from what was measured. */
export function outcomeOf(side: Pick<LedgerSide, 'lines'>, column: MetricColumn, t: Translate): string {
  const [line] = side.lines
  const less = change(column, line?.measures[column]?.metric ?? '', true, t)
  switch (line?.state) {
    case 'saves-quality-held':
    case 'saves-quality-lost':
    case 'saves-quality-not-proven':
    case 'saves-quality-not-measured':
      return `${less}, ${workOf(line, t)}`
    case 'saving-not-proven':
      return unproven(line, column, less, t)
    case 'costs-more':
      return dearer(line, column, less, t)
    case 'too-few-to-tell':
      return t('Too few cases to tell', 'Poucos casos para saber')
    case 'no-change':
      return t('No difference', 'Nenhuma diferença')
    case 'no-saving-claimed': {
      const claim = t('No saving is claimed', 'Nenhuma economia é afirmada')
      return line.quality?.verdict === 'worse' ? `${claim}, ${workOf(line, t)}` : claim
    }
    default:
      return t('No data yet', 'Ainda sem dados')
  }
}

export const KINDS = ['saved', 'catch', 'unproven', 'more'] as const

export type Kind = (typeof KINDS)[number]

/** How a test ended, coarse enough to count: saved, saved with a catch, not proven or used more. */
export function kindOf(line: Line | undefined, column: MetricColumn): Kind {
  if (line?.state === 'saves-quality-held') return 'saved'
  if (line?.state === 'no-saving-claimed') return line.quality?.verdict === 'worse' ? 'catch' : 'unproven'
  if (line?.state?.startsWith('saves') || line?.measures[column]?.verdict === 'improves') return 'catch'
  return line?.state === 'costs-more' ? 'more' : 'unproven'
}

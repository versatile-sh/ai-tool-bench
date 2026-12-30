import { droppedWords } from '../../../src/data/counted.ts'
import { duel, type Duel } from '../../../src/data/duel.ts'
import { int, percent } from '../../../src/format.ts'
import type { Words } from '../../../src/data/status.ts'
import { Cells } from '../../figures/panel.tsx'
import { betweenOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Rights } from './data.server.ts'
import { Pair } from './pair.tsx'

type Language = ReturnType<typeof useLanguage>

type Entry = {
  key: string
  label: string
  pair?: Duel
  share?: [number, number]
  range?: string
  missing?: string
}

const sharesOf = ([a, b]: [number, number]): [number, number] => {
  const top = Math.max(a, b) || 1
  return [a / top, b / top]
}

function Pairs({ entries, columns }: { entries: Entry[]; columns: 2 | 3 }) {
  const { t } = useLanguage()
  return (
    <Cells columns={columns}>
      {entries.map(({ key, label, pair, share, range, missing }) => (
        <Pair
          key={key}
          label={label}
          names={[t('Without', 'Sem'), t('With', 'Com')]}
          values={pair?.texts}
          better={pair?.marks[0] === 'better' ? 'without' : pair?.marks[1] === 'better' ? 'with' : 'same'}
          difference={pair?.note}
          chance={pair?.chance}
          note={pair?.marks[0] === 'equal' ? pair.note : pair?.chance && !pair.unasked ? range : undefined}
          share={share}
          best={t('Better', 'Melhor')}
          missing={missing ?? t('not measured', 'não medido')}
        />
      ))}
    </Cells>
  )
}

type Right = Rights['rows'][number]

const RIGHTS: [Right['key'], Words][] = [
  ['cost', { en: 'Price per right result', 'pt-br': 'Preço por resultado certo' }],
  ['time', { en: 'Total time per right result', 'pt-br': 'Tempo total por resultado certo' }],
  ['tokens', { en: 'Tokens per right result', 'pt-br': 'Tokens por resultado certo' }],
]

function rightOf(key: Right['key'], name: Words, rows: Right[], { t, language }: Language): Entry {
  const row = rows.find((candidate) => candidate.key === key)
  const label = name[language]
  if (!row) return { key, label }
  const { before, after, interval, metric, verdict } = row
  if (before === undefined || after === undefined)
    return { key, label, missing: t('no right result', 'nenhum resultado certo') }
  const values: [number, number] = [before, after]
  return {
    key,
    label,
    pair: duel(language, { metric, better: 'lower' }, values, verdict),
    share: sharesOf(values),
    range: betweenOf(language, interval),
  }
}

/** Quality, price and time as one change against the agent alone, never shown without its weights. */
function Together({ joined }: { joined: NonNullable<Rights['joined']> }) {
  const { t, language } = useLanguage()
  const { change, interval, withheld, parts } = joined
  const weights = parts.map((part) => `${part.name[language]} ${int(language, part.weight)}`).join(', ')
  const range = interval?.map((end) => percent(language, end)).join(t(' to ', ' a '))
  const number =
    withheld?.[language] ??
    (change === undefined
      ? undefined
      : t(
          `Quality, price and time together: ${percent(language, change)}${range ? ` (range ${range})` : ''}. Below zero is better.`,
          `Qualidade, preço e tempo juntos: ${percent(language, change)}${range ? ` (faixa ${range})` : ''}. Abaixo de zero é melhor.`,
        ))
  if (!number) return null
  return <p>{`${number} ${t(`Weights: ${weights}.`, `Pesos: ${weights}.`)}`}</p>
}

/** What one right result takes: the failed runs count too, so a side that fails more pays for it here. */
export function PerRight({ rights, columns }: { rights: Rights | undefined; columns: 2 | 3 }) {
  const words = useLanguage()
  const { t, language } = words
  if (!rights) return null
  const shown = RIGHTS.filter(([key]) => columns === 3 || key !== 'time')
  return (
    <div className="t-rights">
      <p>
        {t(
          'All runs, also the failed ones, divided by the right results.',
          'Todas as execuções, também as que falharam, divididas pelos resultados certos.',
        )}
        {rights.dropped > 0 && ` ${droppedWords(language, rights.dropped)}`}
      </p>
      <Pairs columns={columns} entries={shown.map(([key, name]) => rightOf(key, name, rights.rows, words))} />
      {rights.joined && <Together joined={rights.joined} />}
    </div>
  )
}

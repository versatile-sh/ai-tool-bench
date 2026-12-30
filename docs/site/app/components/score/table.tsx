import { COUNTED } from '../../../src/data/answers.ts'
import { isFilled, stretches, type Filled, type MeasureId } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { useLanguage } from '../use-language.ts'
import type { Score } from './data.server.ts'
import {
  differenceOf,
  isBare,
  judgementOf,
  NAMES,
  NO_RANGE,
  partOf,
  reasonOf,
  UNITS,
  valueOf,
} from './words.ts'

type Language = ReturnType<typeof useLanguage>

function unitOf(id: MeasureId, score: Score, { language }: Language): string | undefined {
  if (id === 'factsRead' && !score.card.model) return score.task?.kept[language]
  return UNITS[id]?.[language]
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

type LineProps = { row: Filled; score: Score; names: [string, string]; label?: string }

/** One measure with both sides; `label` names a check that is none of the ten. */
function Line({ row, score, names, label }: LineProps) {
  const words = useLanguage()
  const { language } = words
  const unit = label ? undefined : unitOf(row.id, score, words)
  return (
    <tr>
      <th scope="row">
        {label ?? NAMES[row.id][language]}
        {unit && <small>{unit}</small>}
        {!label && row.id === 'factsRead' && score.card.model && (
          <details className="s-note">
            <summary className="k-link">{words.t('How it counts', 'Como conta')}</summary>
            <p>
              {words.t(
                'A fact that the AI never looked for counts as missing too.',
                'Um fato que a IA nunca procurou também conta como faltando.',
              )}
            </p>
          </details>
        )}
      </th>
      {row.sides.map((side, index) => {
        const part = partOf(language, row.id, side)
        return (
          <td key={names[index]} data-side={index ? 'with' : 'without'} data-label={names[index]}>
            <b>{valueOf(language, row.id, side)}</b>
            {part && <small>{part}</small>}
          </td>
        )
      })}
      <td data-tone={toneOfRow(row)}>
        <b>
          {differenceOf(language, row)}
          {isBare(row) && ' *'}
        </b>
        {!isBare(row) && <small>{judgementOf(language, row)}</small>}
      </td>
    </tr>
  )
}

/** The ten measures, always in the same place, both sides side by side; a run without numbers is one row. */
export function Table({ score, name }: { score: Score; name: string }) {
  const words = useLanguage()
  const { t, language } = words
  const names: [string, string] = [t('Without', 'Sem'), name]
  const beside = score.card.beside.map(({ name: check, ...taken }) => ({
    check,
    row: { ...taken, id: 'factsRead' } satisfies Filled,
  }))
  const bare = [...score.card.rows.filter(isFilled), ...beside.map(({ row }) => row)].some(isBare)
  return (
    <table className="s-table">
      {bare && <caption>{`* ${NO_RANGE[language]}`}</caption>}
      <thead>
        <tr>
          <th scope="col">{t('Measure', 'Medida')}</th>
          <th scope="col">{names[0]}</th>
          <th scope="col" data-side="with">
            {names[1]}
          </th>
          <th scope="col">{t('Difference', 'Diferença')}</th>
        </tr>
      </thead>
      <tbody>
        {stretches(score.card.rows).map((row) =>
          'ids' in row ? (
            <tr className="s-none" key={row.ids[0]}>
              <td colSpan={4}>
                {row.ids.map((id) => NAMES[id][language]).join(', ')}. {reasonOf(language, row.why, row.ids)}
              </td>
            </tr>
          ) : (
            isFilled(row) && <Line key={row.id} row={row} score={score} names={names} />
          ),
        )}
        {beside.map(({ check, row }) => (
          <Line
            key={check}
            row={row}
            label={capital(COUNTED[check]?.[language] ?? check)}
            score={score}
            names={names}
          />
        ))}
      </tbody>
    </table>
  )
}

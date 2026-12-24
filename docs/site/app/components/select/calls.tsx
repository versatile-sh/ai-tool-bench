import { useState } from 'react'
import { Link } from 'react-router'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import { Bold, Fold, Segmented, State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { CallRow, PastedRow, Select } from './data.server.ts'
import { Goes } from './parts.tsx'
import { DECISIONS, mostWords, toneFor, type Standing } from './words.ts'

const FIRST = 8
const SHORT: Partial<Record<Standing, Words>> = {
  asks: { en: 'Asks first', 'pt-br': 'Pergunta' },
  waits: { en: 'Waits', 'pt-br': 'Espera' },
}
const ORDER: Standing[] = ['on', 'asks', 'waits', 'off']

/** Every call and every pasted text that it knows, what is on first. */
export function rowsOf({ on, asks, waits, off, pasted }: Omit<Select, 'examples'>): (CallRow | PastedRow)[] {
  const all = [...pasted, ...on, ...asks, ...waits, ...off.flatMap(({ rows }) => rows)]
  return ORDER.flatMap((standing) => all.filter((row) => row.standing === standing))
}

/** The reason in a few words: what it saves and what is lost, or the question that said no. */
function Reason({ row: { standing, brief, no, lost } }: { row: CallRow }) {
  const { t, language } = useLanguage()
  if (standing === 'off' || !brief) return no[language]
  const result = `${brief.number[language]} ${brief.of[language]}`
  if (!lost) return result
  const nothing = lost.en === 'nothing'
  return `${result}, ${nothing ? t('nothing lost', 'nada se perde') : t('something gets lost', 'algo se perde')}`
}

/** What comes in when nobody typed it: a text that a person pastes, or one for the start of a session. */
function Named({ row }: { row: CallRow | PastedRow }) {
  const { t, language } = useLanguage()
  if (!('text' in row)) return <b>{t('Start of a session', 'Começo de uma sessão')}</b>
  return (
    <b>
      {row.text[language]} <small>{t('pasted', 'colado')}</small>
    </b>
  )
}

/** One call at first sight: what comes in, where it goes, the reason and the decision; a click opens the rest. */
function Row({ row }: { row: CallRow | PastedRow }) {
  const { t, language, path } = useLanguage()
  const { typed, standing, toned, why, test } = row
  return (
    <li>
      <Fold
        title={
          <span className="ren-call">
            {typed ? <code>{typed[language]}</code> : <Named row={row} />} <Goes {...row} />{' '}
            <span className="ren-reason">
              <Reason row={row} />
            </span>{' '}
            <State is={toneFor(standing, toned.tone)}>{DECISIONS[standing][language]}</State>
          </span>
        }
      >
        <div className="ren-why">
          <p>
            <Bold>{why[language]}</Bold>
          </p>
          {test && (
            <Link to={path(test.href)}>
              {t('The test', 'O teste')}: {test.name[language]}
            </Link>
          )}
        </div>
      </Fold>
    </li>
  )
}

const Rows = ({ rows }: { rows: (CallRow | PastedRow)[] }) => (
  <ul className="ren-calls">
    {rows.map((row) => (
      <Row key={row.id} row={row} />
    ))}
  </ul>
)

/** What it calls today, all of it or one decision at a time; the first ones at once and the rest behind a click. */
export function Calls(select: Omit<Select, 'examples'>) {
  const { t, language, path } = useLanguage()
  const [picked, pick] = useState<string>('all')
  const all = rowsOf(select)
  const rows = picked === 'all' ? all : all.filter(({ standing }) => standing === picked)
  const rest = rows.slice(FIRST)
  const count = (standing: Standing): number => all.filter((row) => row.standing === standing).length
  const options = [
    { value: 'all', name: t('All', 'Todas'), of: all.length },
    ...ORDER.map((standing) => ({
      value: standing,
      name: SHORT[standing]?.[language] ?? DECISIONS[standing][language],
      of: count(standing),
    })),
  ].filter(({ of }) => of > 0)
  return (
    <div className="ren-list">
      <Segmented
        name="ren-standing"
        legend={t('Which calls', 'Quais chamadas')}
        value={picked}
        onChange={pick}
        options={options.map(({ value, name, of }) => ({
          value,
          label: (
            <>
              {name} <small>{int(language, of)}</small>
            </>
          ),
        }))}
      />
      <Rows rows={rows.slice(0, FIRST)} />
      {rest.length > 0 && (
        <Fold
          key={picked}
          title={t(`Show ${int(language, rest.length)} more`, `Mostrar mais ${int(language, rest.length)}`)}
        >
          <Rows rows={rest} />
        </Fold>
      )}
      <p className="ren-note">
        <Link to={path('/best')}>
          {t(
            `One rule with ${int(language, select.questions)} questions`,
            `Uma regra com ${int(language, select.questions)} perguntas`,
          )}
        </Link>
        {t(' decides about each call.', ' decide sobre cada chamada.')}
        {select.most !== undefined && ` ${mostWords(language, select.most)}`}
      </p>
    </div>
  )
}

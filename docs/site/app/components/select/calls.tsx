import { useState } from 'react'
import { Link } from 'react-router'
import type { Standing } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import { Bold, Fold, Segmented, State } from '../../kit/index.tsx'
import { capital } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { CallRow, Select } from './data.server.ts'
import { Named } from './parts.tsx'
import { COUNTED, countSaid, DECISIONS, MAYBE_LUCK, mostWords, ORDER, rightWords, toneFor } from './words.ts'

const SHORT: Partial<Record<Standing, Words>> = {
  asks: { en: 'Asks first', 'pt-br': 'Pergunta' },
  waits: { en: 'Not yet', 'pt-br': 'Ainda não' },
}

/** The reason in a few words: what it saves and what is lost, or why it is not on. */
function Reason({ row: { standing, brief, no, lost } }: { row: CallRow }) {
  const { t, language } = useLanguage()
  if (standing === 'off' || !brief) return no[language]
  const result = `${brief.number[language]} ${brief.of[language]}`
  if (!lost) return result
  const nothing = lost.en === 'nothing'
  return `${result}, ${nothing ? t('nothing lost', 'nada se perde') : t('something gets lost', 'algo se perde')}`
}

/** How many whole jobs came out right, with it and without it. */
function RightJobs({ row: { standing, right } }: { row: CallRow }) {
  const { language } = useLanguage()
  if (!right) return null
  const passed = standing === 'on' || standing === 'asks'
  return (
    <p>
      {rightWords(language, right)}
      {passed && right.with < right.without && ` ${MAYBE_LUCK[language]}`}
    </p>
  )
}

/** Why a call stands where it stands, with its test. */
function Why({ row }: { row: CallRow }) {
  const { t, language, path } = useLanguage()
  const { why, test } = row
  return (
    <div className="ren-why">
      <p>
        <Bold>{why[language]}</Bold>
      </p>
      <RightJobs row={row} />
      {test && (
        <Link to={path(test.href)}>
          {t('The test', 'O teste')}: {test.name[language]}
        </Link>
      )}
    </div>
  )
}

/** One call at first sight: its name, the reason and the decision; a click opens the rest. */
function Row({ row }: { row: CallRow }) {
  const { language } = useLanguage()
  const { name, tool, ours, next, standing, toned } = row
  return (
    <li>
      <Fold
        title={
          <span className="ren-call">
            <Named name={name} tool={tool} ours={ours} next={next} />{' '}
            <span className="ren-reason">
              <Reason row={row} />
            </span>{' '}
            <State is={toneFor(standing, toned.tone)}>{DECISIONS[standing][language]}</State>
          </span>
        }
      >
        <Why row={row} />
      </Fold>
    </li>
  )
}

/** One call that is on, in large letters: its name, what its text loses and what it saves. */
function On({ row }: { row: CallRow }) {
  const { language } = useLanguage()
  const { name, tool, ours, next, brief, loses } = row
  return (
    <li>
      <Fold
        title={
          <span className="ren-call">
            <Named name={name} tool={tool} ours={ours} next={next} />{' '}
            <span className="ren-reason">{loses && capital(loses[language])}</span>{' '}
            <State is="good">
              {brief ? `${brief.number[language]} ${brief.of[language]}` : DECISIONS.on[language]}
            </State>
          </span>
        }
      >
        <Why row={row} />
      </Fold>
    </li>
  )
}

const Rows = ({ rows }: { rows: CallRow[] }) => (
  <ul className="ren-calls">
    {rows.map((row) => (
      <Row key={row.id} row={row} />
    ))}
  </ul>
)

/** The calls of one kind behind one line: what a person is doing, and how many of them came the furthest. */
function Kind({ name, rows, open }: { name: Words; rows: CallRow[]; open: boolean }) {
  const { t, language } = useLanguage()
  const furthest = ORDER.find((one) => rows.some(({ standing }) => standing === one)) ?? 'off'
  const count = rows.filter(({ standing }) => standing === furthest).length
  return (
    <li>
      <Fold
        open={open}
        title={<b className="ren-kind">{name[language]}</b>}
        note={
          count < rows.length &&
          t(`${int(language, rows.length)} calls`, `${int(language, rows.length)} chamadas`)
        }
        side={<State is={COUNTED[furthest].tone}>{countSaid(language, furthest, count)}</State>}
      >
        <Rows rows={rows} />
      </Fold>
    </li>
  )
}

/** The calls that are not on, all of them or one decision at a time, by what a person is doing. */
function Others({ rows: all, kinds: names, counts }: Pick<Select, 'rows' | 'kinds' | 'counts'>) {
  const { t, language } = useLanguage()
  const [picked, pick] = useState<string>('all')
  const rows = picked === 'all' ? all : all.filter(({ standing }) => standing === picked)
  const kinds = names
    .map((name) => ({ name, own: rows.filter(({ category }) => category?.en === name.en) }))
    .filter(({ own }) => own.length > 0)
  const options = [
    { value: 'all', name: t('All', 'Todas'), of: all.length },
    ...ORDER.filter((standing) => standing !== 'on').map((standing) => ({
      value: standing,
      name: SHORT[standing]?.[language] ?? DECISIONS[standing][language],
      of: counts[standing],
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
      {kinds.length > 0 ? (
        <ul key={picked} className="ren-calls ren-kinds">
          {kinds.map(({ name, own }) => (
            <Kind key={name.en} name={name} rows={own} open={picked !== 'all'} />
          ))}
        </ul>
      ) : (
        <Rows rows={rows} />
      )}
    </div>
  )
}

/** Where the list comes from, what a call has to pass, and how much all of it can save at most. */
function About({
  questions,
  most,
  tableAt,
  recorded,
  installed,
}: Pick<Select, 'questions' | 'most' | 'tableAt' | 'recorded' | 'installed'>) {
  const { t, language, path } = useLanguage()
  return (
    <div className="ren-why">
      {tableAt && installed && (
        <p>
          {t('This is the table of the next version', 'Esta é a tabela da próxima versão')}
          {recorded &&
            t(`, with recordings up to ${recorded.en}`, `, com gravações até ${recorded['pt-br']}`)}
          {t('. Today you install version ', '. Hoje você instala a versão ')}
          <a href={tableAt}>{t(`${installed}, with its own table`, `${installed}, com a tabela dela`)}</a>.
        </p>
      )}
      {tableAt && !installed && (
        <p>
          {t('This is ', 'Esta é ')}
          <a href={tableAt}>{t("the program's own table", 'a tabela do próprio programa')}</a>
          {recorded &&
            t(`, with recordings up to ${recorded.en}`, `, com gravações até ${recorded['pt-br']}`)}
          .
        </p>
      )}
      <p>
        {t('A call is on only after it passes ', 'Uma chamada só fica ligada depois de passar em ')}
        <Link to={path('/best')}>
          {t(
            `one rule with ${int(language, questions)} questions`,
            `uma regra com ${int(language, questions)} perguntas`,
          )}
        </Link>
        .
      </p>
      {most !== undefined && <p>{mostWords(language, most)}</p>}
    </div>
  )
}

/** What it calls today in large letters; every other call, and where the list comes from, is one click away. */
export function Calls({ rows, kinds, counts, ...about }: Omit<Select, 'examples' | 'pasted'>) {
  const { t, language } = useLanguage()
  const [on, others] = [
    rows.filter(({ standing }) => standing === 'on'),
    rows.filter(({ standing }) => standing !== 'on'),
  ]
  const many = int(language, others.length)
  return (
    <div>
      {on.length > 0 ? (
        <ul className="ren-calls ren-on">
          {on.map((row) => (
            <On key={row.id} row={row} />
          ))}
        </ul>
      ) : (
        <p className="ren-none">{t('Nothing is on yet.', 'Nada está ligado ainda.')}</p>
      )}
      {others.length > 0 && (
        <Fold
          title={
            on.length > 0
              ? t(`The other ${many}, and why not`, `As outras ${many}, e por que não`)
              : t(`All ${many}, and why not`, `Todas as ${many}, e por que não`)
          }
        >
          <Others rows={others} kinds={kinds} counts={counts} />
        </Fold>
      )}
      <Fold title={t('About this list', 'Sobre esta lista')}>
        <About {...about} />
      </Fold>
    </div>
  )
}

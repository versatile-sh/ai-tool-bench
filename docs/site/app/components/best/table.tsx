import { Fragment } from 'react'
import { Link } from 'react-router'
import { NAMED_LOSS } from '../../../src/data/choices.ts'
import { int } from '../../../src/format.ts'
import { State, Words } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { JobRow, Row } from './data.server.ts'
import { JOB_KINDS, KNOWN_TONE, knownWords, type JobKind } from './words.ts'

const SHORT = 16

/** What one types; a long one breaks between its words, never inside an option. */
function Typed({ of }: { of: string }) {
  const words = of.length < SHORT ? [of] : of.split(' ')
  return (
    <code className="best-typed">
      {words.map((word, index) => (
        <Fragment key={index}>
          {index > 0 && ' '}
          <span>{word}</span>
        </Fragment>
      ))}
    </code>
  )
}

function Tried({ row }: { row: Row }) {
  const { language, path } = useLanguage()
  const { test, way, choice } = row
  const spoken = way?.[language]
  const name = spoken ? spoken.includes(', ') ? spoken : <Typed of={spoken} /> : row.name
  const setting = row.setting[language]
  return (
    <>
      {test ? (
        <Link to={path(test.href)} viewTransition>
          {name}
        </Link>
      ) : (
        <b>{name}</b>
      )}
      {choice.version && <small> {choice.version}</small>}
      {setting && <small className="best-setting">{setting}</small>}
    </>
  )
}

/** A sentence about a choice; only a proven change and a loss carry a colour, never the whole of it. */
function Found({ text, tinted: [first, ...rest] }: { text: string; tinted: Row['tinted'] }) {
  const { language } = useLanguage()
  if (!first) return text
  const words = first.text[language]
  const at = text.indexOf(words)
  if (at < 0) return <Found text={text} tinted={rest} />
  return (
    <>
      {text.slice(0, at)}
      {first.tone ? <Words is={first.tone}>{words}</Words> : <Typed of={words} />}
      <Found text={text.slice(at + words.length)} tinted={rest} />
    </>
  )
}

/** One tested tool of a job; the first one also names the job and what is known about it. */
function Line({ job, row, first, asked }: { job: JobRow; row: Row; first: boolean; asked: number }) {
  const { t, language } = useLanguage()
  return (
    <tr data-first={first || undefined}>
      {first ? (
        <th scope="row">
          {job.name[language]} {job.typed && <code>{job.typed}</code>}
        </th>
      ) : (
        <td className="best-again" />
      )}
      <td className="best-known">
        {first && <State is={KNOWN_TONE[job.known]}>{knownWords(job.known, job.kind)[language]}</State>}
      </td>
      <td className="best-tool">
        <Tried row={row} />
      </td>
      <td className="best-why">
        <Found text={row.why[language]} tinted={row.tinted} />
      </td>
      <td className="best-missing" data-label={t('Missing', 'Falta')}>
        {job.known === 'nothing-saves' ? (
          t('A tool that saves.', 'Uma ferramenta que economize.')
        ) : (
          <Found text={row.missing?.[language] ?? ''} tinted={row.typed} />
        )}
      </td>
      <td className="best-passed" data-label={t('questions', 'perguntas')}>
        {t(
          `${int(language, row.passed)} of ${int(language, asked)}`,
          `${int(language, row.passed)} de ${int(language, asked)}`,
        )}
      </td>
    </tr>
  )
}

const shownOf = ({ closest, rows }: JobRow): Row[] => {
  const proven = rows.filter(({ on }) => on)
  return proven.length > 0 ? proven : [closest ?? rows[0]].filter((row) => row !== undefined)
}

function Group({ title, jobs, asked }: { title: string; jobs: JobRow[]; asked: number }) {
  return (
    <tbody>
      <tr className="best-kind">
        <th scope="rowgroup" colSpan={6}>
          {title}
        </th>
      </tr>
      {jobs.flatMap((job) =>
        shownOf(job).map((row, index) => (
          <Line
            key={`${job.id} ${row.choice.test} ${row.choice.side}`}
            job={job}
            row={row}
            first={index === 0}
            asked={asked}
          />
        )),
      )}
    </tbody>
  )
}

/** The place of a job that helps today: a proven way first, then a named loss, a tool before a plain way. */
const helps = ({ known, kind }: JobRow): number | undefined => {
  if (known !== 'proven' && known !== NAMED_LOSS) return undefined
  return (known === 'proven' ? 0 : 2) + (kind === 'plain' ? 1 : 0)
}

/** Every tested job with its proven tools, or with the closest one and what it misses first. */
export function BestTable({ jobs, asked }: { jobs: JobRow[]; asked: number }) {
  const { t, language } = useLanguage()
  const today = jobs.filter((job) => helps(job) !== undefined).toSorted((a, b) => helps(a)! - helps(b)!)
  const rest = jobs.filter((job) => helps(job) === undefined)
  const kinds = [...new Set(rest.map(({ kind }) => kind))]
  return (
    <table className="best-table">
      <thead>
        <tr>
          <th scope="col">{t('Job', 'Tarefa')}</th>
          <th scope="col">{t('Today', 'Hoje')}</th>
          <th scope="col">{t('Tool', 'Ferramenta')}</th>
          <th scope="col">{t('What we found', 'O que encontramos')}</th>
          <th scope="col">{t('Missing first', 'Falta primeiro')}</th>
          <th scope="col">{t('Questions passed', 'Perguntas passadas')}</th>
        </tr>
      </thead>
      {today.length > 0 && (
        <Group title={t('What helps today', 'O que ajuda hoje')} jobs={today} asked={asked} />
      )}
      {kinds.map((kind: JobKind) => (
        <Group
          key={kind}
          title={JOB_KINDS[kind][language]}
          jobs={rest.filter((job) => job.kind === kind)}
          asked={asked}
        />
      ))}
    </table>
  )
}

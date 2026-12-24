import { Fragment, type ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { Fold, Words } from '../../kit/index.tsx'
import { Badges } from '../badges.tsx'
import { Panes } from '../panes.tsx'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { badgesOf, decidedBy } from './badges.ts'
import type { JobRow, Row } from './data.server.ts'
import { groupPath, GROUPS, groupsOf, openedBy, shownOf } from './groups.ts'
import { knownWords, spokenWay } from './words.ts'

const WHOLE = 100

/** A command that breaks only between its words, never behind the signs of an option. */
const Command = ({ typed }: { typed: string }) => (
  <code>
    {typed.split(' ').map((word, index) => (
      <Fragment key={index}>
        {index > 0 && ' '}
        <span>{word}</span>
      </Fragment>
    ))}
  </code>
)

/** A way that needs no tool as code, or the name of a tool. */
function Name({ row }: { row: Row }) {
  const { language } = useLanguage()
  if (!row.way) return row.name
  return spokenWay(row.way)?.[language] ?? <Command typed={row.way[language]} />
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
      {first.tone ? <Words is={first.tone}>{words}</Words> : <code>{words}</code>}
      <Found text={text.slice(at + words.length)} tinted={rest} />
    </>
  )
}

/** Everything else about a choice: the sentence, what is missing, how far it came and the way to its test. */
function Behind({ job, row, asked }: { job: JobRow; row: Row; asked: number }) {
  const { t, language, path } = useLanguage()
  const { test, choice, setting, passed, missing } = row
  const lacks =
    job.known === 'nothing-saves'
      ? t('A tool that saves.', 'Uma ferramenta que economize.')
      : missing?.[language]
  const tested = [row.way ? undefined : row.name, choice.version, setting[language]].filter(Boolean).join(' ')
  const facts = [
    { name: t('Today', 'Hoje'), said: knownWords(job.known, job.kind)[language] },
    { name: t('Missing first', 'Falta primeiro'), said: lacks },
    {
      name: t('Questions passed', 'Perguntas passadas'),
      said: t(
        `${int(language, passed)} of ${int(language, asked)}`,
        `${int(language, passed)} de ${int(language, asked)}`,
      ),
    },
    { name: t('Tested', 'Testado'), said: tested },
  ]
  return (
    <div className="job-behind">
      <p>
        <Found text={row.why[language]} tinted={row.tinted} />
      </p>
      <dl>
        {facts.map(
          ({ name, said }) =>
            said && (
              <div key={name}>
                <dt>{name}</dt>
                <dd>{name === facts[1]?.name ? <Found text={said} tinted={row.typed} /> : said}</dd>
              </div>
            ),
        )}
      </dl>
      {test && (
        <Link to={path(test.href)} viewTransition>
          {t('Open the test', 'Abrir o teste')}: {test.name[language]}
        </Link>
      )}
    </div>
  )
}

/** One job at first sight: what it is, before and after as two bars, and one badge; a click opens the rest. */
function Job({ job, row, asked, most }: { job: JobRow; row: Row; asked: number; most: number }) {
  const { t, language } = useLanguage()
  const { change } = decidedBy(row)
  return (
    <li>
      <Fold
        title={
          <span className="job">
            <b>{job.name[language]}</b>{' '}
            {change === undefined ? (
              <span>{job.typed && <Command typed={job.typed} />}</span>
            ) : (
              <TwoBars
                before={job.typed ? <Command typed={job.typed} /> : t('without it', 'sem ela')}
                after={<Name row={row} />}
                left={WHOLE + change}
                tone={row.toned.tone}
                most={most}
              />
            )}{' '}
            <Badges of={badgesOf(language, row)} />
          </span>
        }
      >
        <Behind job={job} row={row} asked={asked} />
      </Fold>
    </li>
  )
}

/** The jobs of one group with their bars on one scale. */
function Group({ jobs, asked }: { jobs: JobRow[]; asked: number }) {
  const shown = jobs.flatMap((job) => shownOf(job).map((row) => ({ job, row })))
  const most = Math.max(WHOLE, ...shown.map(({ row }) => WHOLE + (decidedBy(row).change ?? 0)))
  return (
    <ul className="jobs">
      {shown.map(({ job, row }) => (
        <Job
          key={`${job.id} ${row.choice.test} ${row.choice.side}`}
          job={job}
          row={row}
          asked={asked}
          most={most}
        />
      ))}
    </ul>
  )
}

/** Every tested job with its proven tools, or with the closest one: one group at a time, what helps today first. */
export function Jobs({
  jobs,
  asked,
  place,
  children,
}: {
  jobs: JobRow[]
  asked: number
  place?: string
  children?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const groups = groupsOf(jobs)
  const open = openedBy(groups, place)
  if (!open) return null
  return (
    <Panes
      id="best-jobs"
      label={t('Kinds of jobs', 'Tipos de tarefa')}
      open={open}
      panes={groups.map(({ id, jobs: own }) => ({
        id,
        to: path(groupPath(groups, id)),
        name: GROUPS[id].name[language],
        short: GROUPS[id].short[language],
        count: own.length,
        shows: <Group jobs={own} asked={asked} />,
      }))}
    >
      {children}
    </Panes>
  )
}

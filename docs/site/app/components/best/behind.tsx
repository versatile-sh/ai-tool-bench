import { Fragment, type ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { Words } from '../../kit/index.tsx'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { decidedBy } from './badges.ts'
import type { JobRow, Row } from './data.server.ts'
import { isSpoken, knownWords, listedJob, lossBadge, savedWords } from './words.ts'
import { NOT_RELEASED } from '../../../src/data/release.ts'

/** The price or the length without a tool, in per cent: the whole bar. */
export const WHOLE = 100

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

/** The name of a tool, or a way that needs none: as code where one types it. */
export function Name({ row: { name, way } }: { row: Row }) {
  const { language } = useLanguage()
  if (!way) return name
  return isSpoken(way) ? way[language] : <Command typed={way[language]} />
}

/** Before and after as two bars; a choice without a number shows the command alone. */
export function Bars({ job: { typed }, row, most }: { job: JobRow; row: Row; most?: number }) {
  const { t } = useLanguage()
  const { change } = decidedBy(row)
  const before = typed && <Command typed={typed} />
  if (change === undefined) return <span>{before}</span>
  return (
    <TwoBars
      before={before || t('without it', 'sem ela')}
      after={<Name row={row} />}
      left={WHOLE + change}
      tone={row.toned.tone}
      most={most}
    />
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
      {first.tone ? <Words is={first.tone}>{words}</Words> : <code>{words}</code>}
      <Found text={text.slice(at + words.length)} tinted={rest} />
    </>
  )
}

/** What one can do for the same job without a tool: the way, what it saves and what its text loses. */
function Simpler({ row }: { row: Row }) {
  const { language } = useLanguage()
  const { change, metric } = decidedBy(row)
  const { named } = row.choice
  return (
    <>
      <Name row={row} />
      {change !== undefined && `: ${savedWords(language, metric, change)}`}
      {named && `, ${lossBadge(language, named.parts)}`}
    </>
  )
}

type Fact = [name: string, said: ReactNode]

/** What is known in a few words each; a fact without words is left out. */
export const Facts = ({ of }: { of: Fact[] }) => (
  <dl>
    {of.map(
      ([name, said]) =>
        said && (
          <div key={name}>
            <dt>{name}</dt>
            <dd>{said}</dd>
          </div>
        ),
    )}
  </dl>
)

/** Everything else about a choice: the sentence, what is missing, how far it came and the way to its test. */
export function Behind({
  job,
  row,
  asked,
  simpler,
  children,
}: {
  job: JobRow
  row: Row
  asked: number
  /** The way without a tool for the same job, where another group shows it. */
  simpler?: Row
  children?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const { test, choice, setting, passed, missing } = row
  const lacks =
    job.known === 'nothing-saves'
      ? t('A tool that saves.', 'Uma ferramenta que economize.')
      : missing?.[language]
  const facts: Fact[] = [
    [t('Job', 'Tarefa'), listedJob(job.id)[language] === job.name[language] ? undefined : job.name[language]],
    [t('Today', 'Hoje'), knownWords(job.known, job.closest)[language]],
    [t('Missing first', 'Falta primeiro'), lacks && <Found text={lacks} tinted={row.typed} />],
    [
      t('Questions passed', 'Perguntas passadas'),
      t(
        `${int(language, passed)} of ${int(language, asked)}`,
        `${int(language, passed)} de ${int(language, asked)}`,
      ),
    ],
    [
      t('Tested', 'Testado'),
      [row.way ? undefined : row.name, row.unreleased ? undefined : choice.version, setting[language]]
        .filter(Boolean)
        .concat(row.unreleased ? `(${NOT_RELEASED[language]})` : [])
        .join(' '),
    ],
    [t('Without installing', 'Sem instalar nada'), simpler && <Simpler row={simpler} />],
  ]
  return (
    <div className="job-behind">
      {children}
      <p>
        <Found text={row.why[language]} tinted={row.tinted} />
      </p>
      <Facts of={facts} />
      {test && (
        <Link to={path(test.href)} viewTransition>
          {t('Open the test', 'Abrir o teste')}: {test.name[language]}
        </Link>
      )}
    </div>
  )
}

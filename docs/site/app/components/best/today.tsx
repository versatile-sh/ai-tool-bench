import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Fold } from '../../figures/fold.tsx'
import { Words as Tinted } from '../../figures/state.tsx'
import { Badges } from '../badges.tsx'
import { capital, share } from '../score/words.ts'
import type { Beyond } from '../select/beyond.server.ts'
import { PROGRAM } from '../../../src/data/program.ts'
import { NEXT, rightWords } from '../select/words.ts'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { badgesOf, type Badge } from './badges.ts'
import { Bars, Behind, Facts, Name, WHOLE } from './behind.tsx'
import type { Dearer, JobRow, Row } from './data.server.ts'
import { shownOf } from './groups.ts'
import { listedJob, NO_TOOL, NONE_BETTER } from './words.ts'

/** One answer in large letters: the job, what to use for it and what comes out; a click opens the rest. */
const Answer = ({
  job,
  name,
  of,
  children,
}: {
  job: string
  name: ReactNode
  of: Badge[]
  children: ReactNode
}) => (
  <li>
    <Fold
      title={
        <span className="job-answer">
          <span>{job}</span> <b>{name}</b> <Badges of={of} />
        </span>
      }
    >
      {children}
    </Fold>
  </li>
)

/** A tool that costs more than it saves, with its two bars and the way to its test. It stands behind the winner only. */
function Costs({ of: { name, version, change, why, right, test } }: { of: Dearer }) {
  const { t, language, path } = useLanguage()
  const more = share(language, change)
  return (
    <div className="job-behind">
      <p>
        {t('Do not use', 'Não use')} {name}:{' '}
        <Tinted is="bad">{t(`${more} more expensive`, `${more} mais cara`)}</Tinted>.
      </p>
      <TwoBars
        before={t('without it', 'sem ela')}
        after={name}
        left={WHOLE + change}
        tone="bad"
        most={WHOLE + change}
      />
      {why && <p>{why[language]}</p>}
      {right && <p>{rightWords(language, right)}</p>}
      <Facts of={[[t('Tested', 'Testado'), version && `${name} ${version}`]]} />
      {test && (
        <Link to={path(test.href)} viewTransition>
          {t('Open the test', 'Abrir o teste')}: {test.name[language]}
        </Link>
      )}
    </div>
  )
}

/** A job for which nothing is proven to be better than nothing installed, with the tools to leave out. */
function Bare({ job: { id, avoid } }: { job: JobRow }) {
  const { language } = useLanguage()
  return (
    <Answer
      job={listedJob(id)[language]}
      name={NO_TOOL[language]}
      of={[{ tone: 'even', text: NONE_BETTER[language] }]}
    >
      {avoid?.map((one) => (
        <Costs key={one.tool} of={one} />
      ))}
    </Answer>
  )
}

/** A job where more right work counts: what to use for it, what was tested against that, and the test. */
function Worth({ of: { id, job, use, won, tested, lost, said, test } }: { of: Beyond }) {
  const { t, language, path } = useLanguage()
  const badges: Badge[] = [{ tone: won.tone, text: won.text[language] }]
  if (id === 'safety') badges.push({ tone: 'even', text: t('costs more', 'custa mais') })
  return (
    <Answer job={job[language]} name={use[language]} of={badges}>
      <div className="job-behind">
        <p>
          {capital(tested[language])}: {lost.text[language]}.
        </p>
        {said.map((one) => (
          <p key={one.en}>{one[language]}</p>
        ))}
        {test && (
          <Link to={path(test.href)} viewTransition>
            {t('Open the test', 'Abrir o teste')}: {test.name[language]}
          </Link>
        )}
      </div>
    </Answer>
  )
}

/** The answers of today, the surest first, and at the end the jobs that are cheapest with nothing installed. */
export function Today({
  jobs,
  plain,
  bare,
  beyond,
  next,
  asked,
}: {
  jobs: JobRow[]
  /** The ways without a tool, which stand beside a tool for the same job. */
  plain: JobRow[]
  /** The jobs for which only tools that cost more are proven. */
  bare: JobRow[]
  /** The jobs where the price is not the question. */
  beyond?: Beyond[]
  /** The tests of the ways of ours that our program calls only from its next version on. */
  next?: string[]
  asked: number
}) {
  const { t, language } = useLanguage()
  const comes = ({ choice }: Row): boolean => next?.includes(`${choice.test} ${choice.side}`) ?? false
  return (
    <>
      {jobs.every(({ known }) => known !== 'proven') && (
        <p>
          {t(
            'No tool clearly saves on a job yet.',
            'Nenhuma ferramenta economiza com clareza numa tarefa ainda.',
          )}
        </p>
      )}
      <ul className="jobs job-answers">
        {jobs.flatMap((job) =>
          shownOf(job).map((row) => (
            <Answer
              key={`${row.choice.test} ${row.choice.side}`}
              job={listedJob(job.id)[language]}
              name={
                <>
                  <Name row={row} />
                  {comes(row) && (
                    <small>
                      {PROGRAM}, {NEXT[language]}
                    </small>
                  )}
                </>
              }
              of={badgesOf(language, row)}
            >
              <Behind
                job={job}
                row={row}
                asked={asked}
                simpler={row.way ? undefined : plain.find(({ id }) => id === job.id)?.closest}
              >
                <Bars job={job} row={row} />
              </Behind>
              {job.avoid?.map((one) => (
                <Costs key={one.tool} of={one} />
              ))}
            </Answer>
          )),
        )}
        {beyond?.map((one) => (
          <Worth key={one.id} of={one} />
        ))}
        {bare.map((job) => (
          <Bare key={job.id} job={job} />
        ))}
      </ul>
    </>
  )
}

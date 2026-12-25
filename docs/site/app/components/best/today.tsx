import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Fold } from '../../kit/index.tsx'
import { Badges } from '../badges.tsx'
import { share } from '../score/words.ts'
import { TwoBars } from '../two-bars.tsx'
import { useLanguage } from '../use-language.ts'
import { badgesOf, type Badge } from './badges.ts'
import { Bars, Behind, Facts, Name, WHOLE } from './behind.tsx'
import type { Dearer, JobRow } from './data.server.ts'
import { shownOf } from './groups.ts'
import { listedJob } from './words.ts'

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

/** A tool that costs more than it saves, with its two bars and the way to its test. */
function Costs({ of: { name, version, job, change, why, test } }: { of: Dearer }) {
  const { t, language, path } = useLanguage()
  const more = share(language, change)
  return (
    <Answer
      job={job[language]}
      name={name}
      of={[{ tone: 'bad', text: t(`${more} more expensive`, `${more} mais cara`) }]}
    >
      <div className="job-behind">
        <TwoBars
          before={t('without it', 'sem ela')}
          after={name}
          left={WHOLE + change}
          tone="bad"
          most={WHOLE + change}
        />
        {why && <p>{why[language]}</p>}
        <Facts of={[[t('Tested', 'Testado'), version && `${name} ${version}`]]} />
        <Link to={path(test.href)} viewTransition>
          {t('Open the test', 'Abrir o teste')}: {test.name[language]}
        </Link>
      </div>
    </Answer>
  )
}

/** The answers of today, the surest first, and at the end the tools that make a job cost more. */
export function Today({
  jobs,
  plain,
  dearer,
  asked,
}: {
  jobs: JobRow[]
  /** The ways without a tool, which stand beside a tool for the same job. */
  plain: JobRow[]
  dearer: Dearer[]
  asked: number
}) {
  const { t, language } = useLanguage()
  return (
    <>
      {jobs.every(({ known }) => known !== 'proven') && (
        <p>
          {t('No tool is proven for a job yet.', 'Nenhuma ferramenta está comprovada para uma tarefa ainda.')}
        </p>
      )}
      <ul className="jobs job-answers">
        {jobs.flatMap((job) =>
          shownOf(job).map((row) => (
            <Answer
              key={`${row.choice.test} ${row.choice.side}`}
              job={listedJob(job.id)[language]}
              name={<Name row={row} />}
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
            </Answer>
          )),
        )}
        {dearer.map((one) => (
          <Costs key={one.tool} of={one} />
        ))}
      </ul>
    </>
  )
}

import type { ReactNode } from 'react'
import { Fold } from '../../kit/index.tsx'
import { Badges } from '../badges.tsx'
import { Panes } from '../panes.tsx'
import { useLanguage } from '../use-language.ts'
import { badgesOf, decidedBy } from './badges.ts'
import { Bars, Behind, WHOLE } from './behind.tsx'
import type { Dearer, JobRow, Row } from './data.server.ts'
import { groupPath, GROUPS, groupsOf, openedBy, shownOf } from './groups.ts'
import { Today } from './today.tsx'
import { listedJob } from './words.ts'

/** One job at first sight: what it is, before and after as two bars, and one badge; a click opens the rest. */
function Job({ job, row, asked, most }: { job: JobRow; row: Row; asked: number; most: number }) {
  const { language } = useLanguage()
  return (
    <li>
      <Fold
        title={
          <span className="job">
            <b>{listedJob(job.id)[language]}</b> <Bars job={job} row={row} most={most} />{' '}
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

/** Every tested job with its proven tools, or with the closest one: one group at a time, the answers of today first. */
export function Jobs({
  jobs,
  dearer,
  asked,
  place,
  children,
}: {
  jobs: JobRow[]
  dearer: Dearer[]
  asked: number
  place?: string
  children?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const groups = groupsOf(jobs)
  const plain = jobs.filter(({ kind }) => kind === 'plain')
  return (
    <Panes
      id="best-jobs"
      label={t('Kinds of jobs', 'Tipos de tarefa')}
      open={openedBy(groups, place)}
      panes={groups.map(({ id, jobs: own }) => ({
        id,
        to: path(groupPath(groups, id)),
        name: GROUPS[id].name[language],
        short: GROUPS[id].short[language],
        count: own.length + (id === 'today' ? dearer.length : 0),
        shows:
          id === 'today' ? (
            <Today jobs={own} plain={plain} dearer={dearer} asked={asked} />
          ) : (
            <Group jobs={own} asked={asked} />
          ),
      }))}
    >
      {children}
    </Panes>
  )
}

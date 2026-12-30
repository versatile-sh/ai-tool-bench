import type { ReactNode } from 'react'
import { COST } from '../../../src/data/choices.ts'
import { int } from '../../../src/format.ts'
import { Fold } from '../../figures/fold.tsx'
import type { Beyond } from '../select/beyond.server.ts'
import { Badges } from '../badges.tsx'
import { Panes } from '../panes.tsx'
import { useLanguage } from '../use-language.ts'
import { badgesOf, decidedBy } from './badges.ts'
import { Bars, Behind, WHOLE } from './behind.tsx'
import type { JobRow, Row } from './data.server.ts'
import { bareOf, groupPath, GROUPS, groupsOf, openedBy, shownOf } from './groups.ts'
import { Today } from './today.tsx'
import { listedJob, NO_TOOL } from './words.ts'

const best = (t: (en: string, pt: string) => string, name: string): string =>
  `${t('Best', 'Melhor')}: ${name.toLowerCase()}`

/** One job at first sight: what it is, before and after as two bars, and one badge; a click opens the rest. */
function Job({ job, row, asked, most }: { job: JobRow; row: Row; asked: number; most: number }) {
  const { t, language } = useLanguage()
  const none = row.on || row.named || row.way ? undefined : best(t, NO_TOOL[language])
  return (
    <li>
      <Fold
        title={
          <span className="job">
            <b>
              {listedJob(job.id)[language]} {none && <small>{none}</small>}
            </b>{' '}
            <Bars job={job} row={row} most={most} /> <Badges of={badgesOf(language, row)} />
          </span>
        }
      >
        <Behind job={job} row={row} asked={asked} />
      </Fold>
    </li>
  )
}

/** True for a way without a tool that was only compared by the length of its output. */
const isTextOnly = ({ way, on, named, choice }: Row): boolean =>
  way !== undefined && !on && !named && choice.metric !== COST && choice.wholeJobs === undefined

/** The jobs of one group with their bars on one scale, and once above them which ones no whole job has used. */
function Group({ jobs, asked }: { jobs: JobRow[]; asked: number }) {
  const { t, language } = useLanguage()
  const shown = jobs.flatMap((job) => shownOf(job).map((row) => ({ job, row })))
  const most = Math.max(WHOLE, ...shown.map(({ row }) => WHOLE + (decidedBy(row).change ?? 0)))
  const [texts, all] = [shown.filter(({ row }) => isTextOnly(row)).length, shown.length].map((count) =>
    int(language, count),
  )
  return (
    <>
      {shown.some(({ row }) => isTextOnly(row)) && (
        <p className="jobs-note">
          {t(
            `For ${texts} of these ${all} we compared only the length of the output. Whole jobs with Claude: not tested yet.`,
            `Em ${texts} destes ${all} comparamos só o tamanho da saída. Tarefas inteiras com o Claude: ainda sem teste.`,
          )}
        </p>
      )}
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
    </>
  )
}

/** Every tested job with its proven tools, or with the closest one: one group at a time, the answers of today first. */
export function Jobs({
  jobs,
  handed,
  beyond,
  next,
  asked,
  place,
  children,
}: {
  jobs: JobRow[]
  /** The texts to paste that have a proven way; they stand under today only. */
  handed?: JobRow[]
  beyond?: Beyond[]
  next?: string[]
  asked: number
  place?: string
  children?: ReactNode
}) {
  const { t, language, path } = useLanguage()
  const groups = groupsOf(jobs)
  const plain = jobs.filter(({ kind }) => kind === 'plain')
  const bare = bareOf(jobs)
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
        count:
          own.length + (id === 'today' ? (handed?.length ?? 0) + bare.length + (beyond?.length ?? 0) : 0),
        shows:
          id === 'today' ? (
            <Today
              jobs={(handed ?? []).concat(own)}
              plain={plain}
              bare={bare}
              beyond={beyond}
              next={next}
              asked={asked}
            />
          ) : (
            <Group jobs={own} asked={asked} />
          ),
      }))}
    >
      {children}
    </Panes>
  )
}

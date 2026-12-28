import { NAMED_LOSS } from '../../../src/data/choices.ts'
import type { Words } from '../../../src/data/status.ts'
import type { JobRow, Row } from './data.server.ts'
import { JOB_KINDS } from './words.ts'

const ORDER = ['today', 'plain', 'commands', 'code', 'web', 'data', 'other'] as const

/** What helps today, or the other jobs of one kind. */
export type GroupId = (typeof ORDER)[number]

const TODAY: Words = { en: 'Today', 'pt-br': 'Hoje' }

/** A group on the selector: its name, a short one for a phone, and the end of its address. */
export const GROUPS: Record<GroupId, { name: Words; short: Words; place: string }> = {
  today: { name: TODAY, short: TODAY, place: 'today' },
  plain: {
    name: { en: 'Without installing', 'pt-br': 'Sem instalar nada' },
    short: { en: 'No install', 'pt-br': 'Sem instalar' },
    place: 'without-installing',
  },
  commands: { name: JOB_KINDS.commands, short: { en: 'Commands', 'pt-br': 'Comandos' }, place: 'commands' },
  code: { name: JOB_KINDS.code, short: { en: 'Code', 'pt-br': 'Código' }, place: 'code' },
  web: { name: JOB_KINDS.web, short: { en: 'Web', 'pt-br': 'Web' }, place: 'web' },
  data: { name: JOB_KINDS.data, short: JOB_KINDS.data, place: 'data' },
  other: { name: JOB_KINDS.other, short: { en: 'Other', 'pt-br': 'Outras' }, place: 'other' },
}

export type Group = { id: GroupId; jobs: JobRow[] }

/** The rows of a job that the page shows: each proven tool once, by the test in which our own program called it where there is one, or the one that came closest. */
export const shownOf = ({ closest, rows }: Pick<JobRow, 'closest' | 'rows'>): Row[] => {
  const on = rows.filter((row) => row.on)
  const proven = on.filter(
    (row) =>
      row ===
      (on.find((one) => one.name === row.name && one.choice.ours) ?? on.find((one) => one.name === row.name)),
  )
  return proven.length > 0 ? proven : [closest ?? rows[0]].filter((row) => row !== undefined)
}

/** The place of a job that helps today: a proven way first, then a named loss, a tool before a plain way. */
const helps = ({ known, kind }: JobRow): number | undefined => {
  if (known !== 'proven' && known !== NAMED_LOSS) return undefined
  return (known === 'proven' ? 0 : 2) + (kind === 'plain' ? 1 : 0)
}

/** The jobs without a proven way for which a tool is proven to cost more: there nothing installed is the answer. */
export const bareOf = (jobs: JobRow[]): JobRow[] =>
  jobs.filter((job) => helps(job) === undefined && (job.avoid?.length ?? 0) > 0)

/** The jobs in their groups. Today comes first, also when nothing helps, with each job once and its best way; the rest stands by kind. */
export function groupsOf(jobs: JobRow[]): Group[] {
  const helping = jobs
    .flatMap((job) => {
      const place = helps(job)
      return place === undefined ? [] : [{ job, place }]
    })
    .toSorted((a, b) => a.place - b.place)
    .map(({ job }) => job)
  const today = helping.filter((job, index) => helping.findIndex(({ id }) => id === job.id) === index)
  const rest = jobs.filter((job) => !today.includes(job))
  return ORDER.map((id) => ({
    id,
    jobs: id === 'today' ? today : rest.filter(({ kind }) => kind === id),
  })).filter((group) => group.id === 'today' || group.jobs.length > 0)
}

/** The page itself opens the first group; every other one has an address below it. */
export const groupPath = (groups: Group[], id: GroupId): string =>
  groups[0]?.id === id ? '/best' : `/best/${GROUPS[id].place}`

/** Whether an address can name this place, also while no job stands there. */
export const isPlace = (place: string): boolean => ORDER.some((id) => GROUPS[id].place === place)

/** The group that an address opens: the one it names while that has jobs, or else the first one. */
export const openedBy = (groups: Group[], place?: string): GroupId =>
  groups.find(({ id }) => GROUPS[id].place === place)?.id ?? 'today'

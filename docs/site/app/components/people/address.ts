import { SIDES, type SideId } from './result.ts'

/** The address of the page of a skill says which texts are open, whose version they show and for which wording. */
export type Opened = { jobs: string[]; side: SideId; ways: Record<string, string> }

const NONE = 'none'

/** Reads the address; without a `text` in it the example of the plan is open. */
export function openedIn(params: URLSearchParams, example?: string): Opened {
  const named = [...new Set(params.getAll('text'))]
  return {
    jobs: (named.length > 0 ? named : [example ?? NONE]).filter((job) => job !== NONE),
    side: SIDES.find((side) => side === params.get('side')) ?? 'skill',
    ways: Object.fromEntries(
      params.getAll('way').flatMap((way) => {
        const [, id, job] = /^(\d+)-(.+)$/.exec(way) ?? []
        return id && job ? [[job, id]] : []
      }),
    ),
  }
}

/** The query that opens exactly these texts. */
export function searchOf({ jobs, side, ways }: Opened): string {
  const params = new URLSearchParams(
    (jobs.length > 0 ? jobs : [NONE]).map((job): [string, string] => ['text', job]),
  )
  if (side !== 'skill') params.set('side', side)
  for (const [job, way] of Object.entries(ways)) if (jobs.includes(job)) params.append('way', `${way}-${job}`)
  return `?${params}`
}

/** The same address with one text opened, or closed when it was open. */
export const toggled = (opened: Opened, job: string): Opened => ({
  ...opened,
  jobs: opened.jobs.includes(job) ? opened.jobs.filter((one) => one !== job) : [...opened.jobs, job],
})

/** The same address with only this text, so that every link leads to one of few pages. */
export const alone = (opened: Opened, job: string): Opened => ({
  ...opened,
  jobs: opened.jobs.filter((one) => one === job),
})

import { SIDES, type SideId } from './result.ts'

/** The address of the page of a skill says which text is shown, whose version of it, and for which wording. */
export type Opened = { job?: string; side: SideId; way?: string }

/** Reads the address. Without a text in it, or with the word that older links had for none, the example is shown. */
export function openedIn(params: URLSearchParams, example?: string): Opened {
  const job = params.getAll('text').find((name) => name !== 'none') ?? example
  const way = params
    .getAll('way')
    .map((one) => /^(\d+)-(.+)$/.exec(one))
    .find((found) => found?.[2] === job)?.[1]
  return { job, side: SIDES.find((side) => side === params.get('side')) ?? 'skill', way }
}

/** The query that shows exactly this. */
export function searchOf({ job, side, way }: Opened): string {
  if (!job) return ''
  const params = new URLSearchParams([['text', job]])
  if (side !== 'skill') params.set('side', side)
  if (way) params.set('way', `${way}-${job}`)
  return `?${params}`
}

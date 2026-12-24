import { lensOfRow } from '../components/lens/data.server.ts'
import { sampleOf } from '../components/score/data.server.ts'
import type { Route } from './+types/pair'

/**
 * One example without and with one side of the test, fetched when a reader opens its row: a few lines of
 * both, and the lens where the test compares the two texts.
 */
export function loader({ params }: Route.LoaderArgs) {
  const { suite, tool, item, arm } = params
  const sample = sampleOf(suite, tool, params.case, item, arm)
  if (!sample) return new Response('Not found', { status: 404 })
  return Response.json({ ...sample, lens: lensOfRow({ suite, tool, test: params.case }, item, arm) })
}

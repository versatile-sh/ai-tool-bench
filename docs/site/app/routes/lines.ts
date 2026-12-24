import type { Route } from './+types/lines'
import { itemLines } from '../../src/data/item.server.ts'

export function loader({ params }: Route.LoaderArgs) {
  const lines = itemLines(params.suite, params.tool, params.case, params.item, params.arm)
  return lines ? Response.json(lines) : new Response('Not found', { status: 404 })
}

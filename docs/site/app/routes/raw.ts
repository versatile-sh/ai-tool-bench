import type { Route } from './+types/raw'
import { itemText } from '../../src/data/item.server.ts'

export function loader({ params }: Route.LoaderArgs) {
  const text = itemText(params.suite, params.tool, params.case, params.item, params.arm)
  return text === undefined
    ? new Response('Not found', { status: 404 })
    : new Response(text, { headers: { 'content-type': 'text/plain; charset=utf-8' } })
}

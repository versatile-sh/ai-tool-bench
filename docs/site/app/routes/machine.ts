import { fileAt } from '../../src/machine/files.server.ts'
import type { Route } from './+types/machine'

/** The files for programs: the map of the site as text, and every number as JSON, open to any other site. */
export function loader({ request }: Route.LoaderArgs) {
  const file = fileAt(new URL(request.url).pathname)
  return file
    ? new Response(file.body, { headers: { 'content-type': file.type, 'access-control-allow-origin': '*' } })
    : new Response('Not found', { status: 404 })
}

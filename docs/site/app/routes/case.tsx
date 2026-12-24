import { redirect } from 'react-router'
import { testPath } from '../../src/data/paths.ts'
import { languageOf } from '../../src/languages.ts'
import { notHere, toolTest } from '../components/tool/data.server.ts'
import type { Route } from './+types/case'

/** An address of the first version of the site: it leads to the page of the test. */
export function loader(args: Route.LoaderArgs) {
  const { params, request } = args
  const { suite, tool, case: id } = params
  if (!toolTest(suite, tool, id)) return notHere(args)
  return redirect(languageOf(new URL(request.url).pathname).prefix + testPath(suite, tool, id), 301)
}

export default function OldAddress() {
  return null
}

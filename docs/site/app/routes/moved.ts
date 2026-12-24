import { redirect } from 'react-router'
import { PROGRAM_PAGE, PROGRAM_PAGES_BEFORE } from '../../src/data/program.ts'
import { languageOf, pathIn, plainPath } from '../../src/languages.ts'
import type { Route } from './+types/moved'

const MOVED: Record<string, string> = {
  '/ai/people': '/skills',
  '/ai/go': '/vxc',
  '/ai/vxc': '/vxc',
  ...Object.fromEntries(PROGRAM_PAGES_BEFORE.map((old) => [old, PROGRAM_PAGE])),
}

/** Sends an old address to the page that took its place, in the same language, for good. */
export const loader = ({ url }: Pick<Route.LoaderArgs, 'url'>) =>
  redirect(pathIn(languageOf(url.pathname), MOVED[plainPath(url.pathname)] ?? '/'), 301)

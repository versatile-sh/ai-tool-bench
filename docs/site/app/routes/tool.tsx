import { data, Outlet, useLocation, useMatches } from 'react-router'
import { copyOf } from '../../src/i18n/index.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { suiteById } from '../../src/suites.ts'
import { selectOfTool } from '../components/select/data.server.ts'
import { ToolCall } from '../components/select/call.tsx'
import { toolHead, type ToolHead } from '../components/tool/data.server.ts'
import { ToolHeader } from '../components/tool/head.tsx'
import { turning } from '../kit/index.tsx'
import type { Route } from './+types/tool'

export function loader({ params }: Route.LoaderArgs) {
  const head = toolHead(params.suite, params.tool)
  if (!head) throw data(null, { status: 404 })
  return { ...head, ours: selectOfTool(head.tool) }
}

export const meta = ({ location, params, loaderData }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  const suite = suiteById(params.suite)
  return pageMeta(
    location.pathname,
    copyOf[id].meta.tool(loaderData?.name ?? params.tool),
    suite?.summary[id] ?? '',
  )
}

export default function ToolLayout({ loaderData }: Route.ComponentProps) {
  const { pathname } = useLocation()
  const said = useMatches().some(
    ({ loaderData: child }) => typeof child === 'object' && child !== null && 'digest' in child,
  )
  return (
    <div className="p-page p-cards t-page">
      <ToolHeader head={loaderData} />
      <div className="t-body" style={turning(pathname)}>
        <Outlet context={loaderData satisfies ToolHead} />
      </div>
      {!said && <ToolCall of={loaderData.ours} whole />}
    </div>
  )
}

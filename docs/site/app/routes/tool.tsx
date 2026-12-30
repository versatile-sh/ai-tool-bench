import { data, Outlet, useLocation, useMatches } from 'react-router'
import { copyOf } from '../../src/i18n/index.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { callOfTool } from '../components/select/tool-call.server.ts'
import { ToolCall } from '../components/select/call.tsx'
import { toolHead, type ToolHead } from '../components/tool/data.server.ts'
import { ToolHeader } from '../components/tool/head.tsx'
import { turning } from '../figures/motion.tsx'
import type { Route } from './+types/tool'

export function loader({ params }: Route.LoaderArgs) {
  const head = toolHead(params.suite, params.tool)
  if (!head) throw data(null, { status: 404 })
  return { ...head, ours: callOfTool(head.tool) }
}

export const meta = ({ location, params, loaderData }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  const { tool, toolAbout } = copyOf[id].meta
  const name = loaderData?.name ?? params.tool
  return pageMeta(location.pathname, tool(name), toolAbout(name))
}

export default function ToolLayout({ loaderData }: Route.ComponentProps) {
  const { pathname } = useLocation()
  const said = useMatches().some(
    ({ loaderData: child }) => typeof child === 'object' && child !== null && 'digest' in child,
  )
  return (
    <div className="k-page p-cards t-page">
      <ToolHeader head={loaderData} />
      <div className="t-body" style={turning(pathname)}>
        <Outlet context={loaderData satisfies ToolHead} />
      </div>
      {!said && <ToolCall of={loaderData.ours} />}
    </div>
  )
}

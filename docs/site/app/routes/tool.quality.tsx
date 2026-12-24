import { useOutletContext } from 'react-router'
import { notHere, toolQuality, type ToolHead } from '../components/tool/data.server.ts'
import { Quality } from '../components/tool/quality.tsx'
import type { Route } from './+types/tool.quality'

export function loader(args: Route.LoaderArgs) {
  const { params } = args
  const checks = toolQuality(params.suite, params.tool)
  if (!checks) return notHere(args)
  return checks
}

export default function QualityPage({ loaderData }: Route.ComponentProps) {
  return <Quality head={useOutletContext<ToolHead>()} checks={loaderData} />
}

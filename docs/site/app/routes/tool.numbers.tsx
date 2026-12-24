import { useOutletContext } from 'react-router'
import { notHere, toolNumbers, type ToolHead } from '../components/tool/data.server.ts'
import { AllNumbers } from '../components/tool/all-numbers.tsx'
import type { Route } from './+types/tool.numbers'

export function loader(args: Route.LoaderArgs) {
  const { params } = args
  const measures = toolNumbers(params.suite, params.tool)
  if (!measures) return notHere(args)
  return measures
}

export default function NumbersPage({ loaderData }: Route.ComponentProps) {
  return <AllNumbers head={useOutletContext<ToolHead>()} measures={loaderData} />
}

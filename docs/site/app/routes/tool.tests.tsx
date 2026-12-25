import { useOutletContext } from 'react-router'
import { Beside } from '../components/tool/beside.tsx'
import { leadTest, notHere, toolTest, type ToolHead } from '../components/tool/data.server.ts'
import { TestPanel } from '../components/tool/test.tsx'
import type { Route } from './+types/tool.tests'

export function loader(args: Route.LoaderArgs) {
  const { params } = args
  const id = params.test ?? leadTest(params.suite, params.tool)
  const test = id && toolTest(params.suite, params.tool, id)
  if (!test) return notHere(args)
  return test
}

export default function TestsPage({ loaderData }: Route.ComponentProps) {
  const { id } = loaderData.meta
  const head = useOutletContext<ToolHead>()
  return (
    <Beside head={head} section="tests" opened={id}>
      <TestPanel key={id} test={loaderData} row={head.tests.find((test) => test.id === id)} />
    </Beside>
  )
}

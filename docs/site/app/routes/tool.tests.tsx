import { useOutletContext } from 'react-router'
import { PROGRAM_ID } from '../../src/data/program.ts'
import { Beside } from '../components/tool/beside.tsx'
import { leadTest, notHere, toolTest, type ToolHead } from '../components/tool/data.server.ts'
import { TestPanel } from '../components/tool/test.tsx'
import { wholes } from '../components/whole/data.server.ts'
import { WholeMoney, WholeSize } from '../components/whole/money.tsx'
import type { Route } from './+types/tool.tests'

export function loader(args: Route.LoaderArgs) {
  const { params } = args
  const id = params.test ?? leadTest(params.suite, params.tool)
  const test = id && toolTest(params.suite, params.tool, id)
  if (!test) return notHere(args)
  return { test, all: params.tool === PROGRAM_ID ? wholes().find((one) => one.id === id) : undefined }
}

export default function TestsPage({ loaderData }: Route.ComponentProps) {
  const { test, all } = loaderData
  const { id } = test.meta
  const head = useOutletContext<ToolHead>()
  return (
    <Beside head={head} section="tests" opened={id}>
      <TestPanel
        key={id}
        test={test}
        row={head.tests.find((one) => one.id === id)}
        size={all && <WholeSize of={all} />}
        money={all && <WholeMoney of={all} />}
      />
    </Beside>
  )
}

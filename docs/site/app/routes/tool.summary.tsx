import { Navigate, redirect, useOutletContext } from 'react-router'
import { testPath } from '../../src/data/paths.ts'
import { languageOf } from '../../src/languages.ts'
import { ToolCall } from '../components/select/call.tsx'
import { selectOfTool } from '../components/select/data.server.ts'
import { digestOf } from '../components/summary/data.server.ts'
import { Summary } from '../components/summary/summary.tsx'
import { leadTest, notHere, toolHead, type ToolHead } from '../components/tool/data.server.ts'
import { Waiting } from '../components/tool/waiting.tsx'
import { useHash } from '../components/use-hash.ts'
import { useLanguage } from '../components/use-language.ts'
import type { Route } from './+types/tool.summary'

export function loader(args: Route.LoaderArgs) {
  const { params, request } = args
  const { suite, tool } = params
  const digest = digestOf(suite, tool)
  if (digest) return { digest, ours: selectOfTool(tool) }
  const test = leadTest(suite, tool)
  if (!test) return toolHead(suite, tool)?.awaited ? undefined : notHere(args)
  throw redirect(languageOf(new URL(request.url).pathname).prefix + testPath(suite, tool, test))
}

export default function SummaryPage({ loaderData }: Route.ComponentProps) {
  const head = useOutletContext<ToolHead>()
  const named = useHash()
  const { path } = useLanguage()
  if (head.tests.some((test) => test.id === named))
    return <Navigate replace to={path(`/${head.suite}/${head.tool}/tests/${named}`)} />
  if (loaderData)
    return (
      <Summary digest={loaderData.digest}>
        <ToolCall of={loaderData.ours} />
      </Summary>
    )
  return head.awaited && <Waiting head={head} />
}

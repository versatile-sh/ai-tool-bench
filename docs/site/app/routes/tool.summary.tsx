import { Navigate, redirect, useOutletContext } from 'react-router'
import { testPath } from '../../src/data/paths.ts'
import { kindsAsked, switchOnOf } from '../../src/data/short-outputs.server.ts'
import { languageOf } from '../../src/languages.ts'
import { ToolCall } from '../components/select/call.tsx'
import { callOfTool } from '../components/select/tool-call.server.ts'
import { flavorRows } from '../components/flavors/rows.ts'
import { FlavorsToday } from '../components/flavors/today.tsx'
import { digestOf } from '../components/summary/data.server.ts'
import { examplesOf } from '../components/summary/example.server.ts'
import { Example } from '../components/summary/example.tsx'
import { sessionsOf } from '../components/summary/session.server.ts'
import { Session } from '../components/summary/session.tsx'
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
  if (digest) {
    const switchOn = switchOnOf(tool)
    const kinds = switchOn && kindsAsked()
    return {
      digest,
      ours: callOfTool(tool),
      examples: examplesOf(suite, tool),
      sessions: sessionsOf(suite, tool),
      flavors: switchOn &&
        kinds && {
          rows: flavorRows(digest, switchOn, kinds),
          asked: [...switchOn.tests, kinds.test],
          refusal: kinds.refusal,
        },
    }
  }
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
      <Summary
        digest={loaderData.digest}
        today={loaderData.flavors && <FlavorsToday {...loaderData.flavors} />}
        example={
          <>
            <Session pairs={loaderData.sessions} tool={head.tool} name={loaderData.digest.name} />
            <Example examples={loaderData.examples} name={loaderData.digest.name} />
          </>
        }
      >
        <ToolCall of={loaderData.ours} />
      </Summary>
    )
  return head.awaited && <Waiting head={head} />
}

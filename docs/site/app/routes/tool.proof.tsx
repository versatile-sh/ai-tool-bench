import { useOutletContext } from 'react-router'
import { Beside } from '../components/tool/beside.tsx'
import { leadTest, notHere, toolProof, type ToolHead } from '../components/tool/data.server.ts'
import { ProofPanel } from '../components/tool/proof.tsx'
import type { Route } from './+types/tool.proof'

export function loader(args: Route.LoaderArgs) {
  const { params } = args
  const id = params.test ?? leadTest(params.suite, params.tool)
  const proof = id && toolProof(params.suite, params.tool, id)
  if (!proof) return notHere(args)
  return proof
}

export default function ProofPage({ loaderData }: Route.ComponentProps) {
  const head = useOutletContext<ToolHead>()
  return (
    <Beside head={head} section="proof" opened={loaderData.id}>
      <ProofPanel key={loaderData.id} proof={loaderData} head={head} />
    </Beside>
  )
}

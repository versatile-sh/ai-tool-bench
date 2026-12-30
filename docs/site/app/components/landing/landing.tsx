import type { ReactNode } from 'react'
import type { InTest } from '../next/data.server.ts'
import { TestedNow } from '../next/next.tsx'
import type { LandingData } from './data.server.ts'
import { Hero } from './hero.tsx'
import { Job } from './job.tsx'
import { Open } from './open.tsx'
import { Ours } from './ours.tsx'
import { SmallerStart } from '../start/start.tsx'
import { WholeRow } from '../whole/whole.tsx'
import { usePick } from './use-pick.ts'

/** The first page: the answer on one ruler, our own program, the same job twice and the benchmark itself. */
export function Landing({ data, inTest }: { data: LandingData; inTest: InTest }) {
  return (
    <div className="lp">
      <Picked data={data}>
        <WholeRow of={data.whole} />
        <SmallerStart of={data.start} />
        <TestedNow inTest={inTest} />
        <Ours ours={data.ours} pasted={data.pasted} verdicts={data.verdicts} />
      </Picked>
      <Open data={data} />
    </div>
  )
}

/** The two places that follow the picked tool. What stands between them is made outside, so a pick skips it. */
function Picked({ data, children }: { data: LandingData; children: ReactNode }) {
  const pick = usePick()
  return (
    <>
      <Hero tools={data.tools} waiting={data.waiting} repository={data.repository} pick={pick} />
      {children}
      <Job tools={data.tools} pick={pick} />
    </>
  )
}

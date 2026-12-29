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
  const pick = usePick()
  return (
    <div className="lp">
      <Hero tools={data.tools} waiting={data.waiting} repository={data.repository} pick={pick} />
      <WholeRow of={data.whole} />
      <SmallerStart of={data.start} />
      <TestedNow inTest={inTest} />
      <Ours ours={data.ours} pasted={data.pasted} verdicts={data.verdicts} />
      <Job tools={data.tools} pick={pick} />
      <Open data={data} />
    </div>
  )
}

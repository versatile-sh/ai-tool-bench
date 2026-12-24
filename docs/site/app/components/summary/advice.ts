import type { FirstPart } from '../../../src/data/first-part.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'

/** What one test says about one use of a tool. */
export type Fact = {
  /** The job it is for, as the table of the best choices names it; whole jobs of every kind have none. */
  job?: string
  /** An AI did whole jobs in it. Otherwise it compares what there is to read. */
  whole: boolean
  change: number
  /** Set only where the change is proven. */
  tone?: 'good' | 'bad'
  /** Something of the text is gone, or more jobs fail. */
  loses: boolean
  /** It is not proven that the work is still as good, so a saving is no advice yet. */
  doubt?: boolean
  /** The recording is a first part, so nothing open is final. */
  first?: FirstPart
  /** How the text came to the AI in the test, where that decides the result. */
  how?: Words
  /** The kind of work of the test, for a tool that pays in one kind and not in another. */
  when?: Words
  pairs?: number
  /** The rule of the benchmark found nothing against this use, or only a loss that it names. */
  allowed?: boolean
  /** The named things that go missing in a text that whole jobs were done with. */
  missing?: Words
  /** A simpler way that is not proven to be worse than the tool, and whether it is proven to be better. */
  simpler?: { name: Words; better: boolean }
}

export type Use = Pick<Fact, 'change' | 'missing' | 'first' | 'how'> & {
  kind: 'whole' | 'text'
  jobs: string[]
}
export type Leave =
  | { kind: 'dearer' | 'longer' | 'loses'; jobs: string[]; change: number }
  | { kind: 'simpler'; name: Words; better: boolean }
  | { kind: 'nothing'; pairs: number; when?: Words }
/** Red only for a proven harm; no clear saving, or a simpler way that is enough, is yellow. */
export const toneOfLeave = ({ kind }: Leave): Tone =>
  kind === 'nothing' || kind === 'simpler' ? 'even' : 'bad'

/** A saving in a complete recording that says nothing certain about the quality. */
export type Open = { jobs: string[]; change: number }

export type Advice = { use?: Use; open?: Open; leave?: Leave; early?: FirstPart }

const jobsOf = (facts: Fact[]): string[] => [...new Set(facts.flatMap(({ job }) => job ?? []))]

/** The facts that decide a use: whole jobs where they came to a result, else what there is to read. */
function deciding(facts: Fact[]): Fact[] {
  const settled = facts.filter(({ whole, tone, first }) => whole && (tone || !first))
  const over = new Set(settled.map(({ job }) => job))
  return [...settled, ...facts.filter((one) => !one.whole && !over.has(one.job))]
}

function payOf(facts: Fact[]): Use | undefined {
  const good = facts
    .filter(
      ({ tone, loses, whole, allowed, doubt, first }) =>
        tone === 'good' && !loses && (whole ? !doubt || first : allowed),
    )
    .toSorted((a, b) => Number(b.whole) - Number(a.whole) || a.change - b.change)
  const best = good.at(0)
  if (!best) return undefined
  const same = good.filter(({ whole }) => whole === best.whole)
  const { change, missing, first, how } = best
  return { kind: best.whole ? 'whole' : 'text', jobs: jobsOf(same), change, missing, first, how }
}

function openOf(facts: Fact[]): Open | undefined {
  const [found] = facts
    .filter(({ whole, tone, loses, doubt, first }) => whole && tone === 'good' && !loses && doubt && !first)
    .toSorted((a, b) => a.change - b.change)
  return found && { jobs: jobsOf([found]), change: found.change }
}

function leaveOf(facts: Fact[], used: boolean): Leave | undefined {
  const dearer = facts.find(({ whole, tone }) => whole && tone === 'bad')
  if (dearer) return { kind: 'dearer', jobs: jobsOf([dearer]), change: dearer.change }
  const simpler = used
    ? facts.find((one) => one.whole && one.tone === 'good' && one.simpler)?.simpler
    : undefined
  if (simpler) return { kind: 'simpler', ...simpler }
  const texts = facts.filter(({ whole, job }) => !whole && job !== undefined)
  const longer = texts.filter(({ tone }) => tone === 'bad')
  if (longer[0]) return { kind: 'longer', jobs: jobsOf(longer), change: longer[0].change }
  const losing = texts.filter(({ loses }) => loses).toSorted((a, b) => a.change - b.change)
  if (losing[0]) return { kind: 'loses', jobs: jobsOf(losing), change: losing[0].change }
  const none = facts.find(({ whole, tone, first }) => whole && !tone && !first)
  if (!none?.pairs) return undefined
  return { kind: 'nothing', pairs: none.pairs, ...(used && none.when && { when: none.when }) }
}

/** When to use a tool and when to leave it, only from what its tests found; `early` while they found nothing. */
export function adviceOf(facts: Fact[]): Advice {
  const own = deciding(facts)
  const use = payOf(own)
  const open = use ? undefined : openOf(own)
  const leave = leaveOf(own, use !== undefined)
  const early = use || open || leave ? undefined : facts.find(({ first }) => first)?.first
  return { ...(use && { use }), ...(open && { open }), ...(leave && { leave }), ...(early && { early }) }
}

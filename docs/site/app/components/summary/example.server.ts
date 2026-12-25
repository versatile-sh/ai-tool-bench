import { evalOf, type Eval } from '../../../src/data/evals.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { toLines } from '../../../src/data/facts.ts'
import { itemView } from '../../../src/data/item.server.ts'
import { lostIn } from '../../../src/data/proofs.ts'
import { dataVersion } from '../../../src/data/store.server.ts'
import { toneOfProof } from '../../../src/data/tone.ts'
import { findTool } from '../../../src/data/tool.server.ts'
import { KINDS, TASKS } from '../../../src/i18n/asked.ts'
import { textProofsOf, type Example } from '../score/data.server.ts'
import {
  askedBy,
  fileOf,
  firstLost,
  headOf,
  misfit,
  rankOf,
  ROWS,
  rowsOf,
  shownLines,
  titlesOf,
  type Recorded,
} from './example.ts'

type Found = {
  meta: Eval
  proof: Example
  slug: string
  arm: string
  command?: string
  characters: number
}

type Named = Found & { label: string }

const TRIES = 30
const LEAST = 8
const FACTS = { en: 'facts', 'pt-br': 'fatos' }

/** Every recorded text of a tool that has both sides published. */
function foundOf(suite: string, tool: string): Found[] {
  return (findTool(suite, tool)?.cases ?? []).flatMap((entry) => {
    const meta = evalOf(entry.id, tool)
    if (!meta || meta.suite !== suite || (meta.model && meta.model !== 'none')) return []
    const test = textProofsOf(meta)
    if (!test) return []
    const items = new Map(entry.items.map((item) => [item.slug, item]))
    return test.proofs.flatMap((proof) => {
      const slug = proof.href?.split('/').at(-1)
      const item = slug === undefined ? undefined : items.get(slug)
      if (!item || slug === undefined) return []
      const characters = item.texts[test.without]?.reduce((sum, ref) => sum + (ref.characters ?? 0), 0) ?? 0
      const command = item.commands[test.without]
      return [{ meta, proof, slug, arm: test.own, command: command && askedBy(command), characters }]
    })
  })
}

/** A tool that ran several programs is read by their names; one that always ran the same, by what it ran on. */
function named(found: Found[]): Named[] {
  const heads = new Set(found.map(({ command }) => headOf(command ?? '')))
  return found.map((one) =>
    Object.assign({ label: heads.size > 1 ? headOf(one.command ?? '') : fileOf(one.proof.job) }, one),
  )
}

/** Where the lines that a check misses are no lines of the work, this says what differs instead. */
const DIFFERING: Record<string, (count: number) => Words> = {
  'yek-packer': (count) =>
    count === 1
      ? { en: 'only 1 file header differs', 'pt-br': 'só 1 cabeçalho de arquivo difere' }
      : { en: `only ${count} file headers differ`, 'pt-br': `só ${count} cabeçalhos de arquivo diferem` },
}

/** What is kept of the facts of one example, by their kind where only one kind lost something. */
function factsOf({ meta, proof }: Found): Recorded['facts'] {
  if (!proof.kept) return undefined
  const [without, own] = proof.kept
  const [only, more] = proof.lost ?? []
  const name = only && !more ? KINDS[only[0]] : undefined
  if (only && name) {
    const form = only[2] === 1 ? 0 : 1
    return {
      count: only[1],
      of: only[2],
      lost: true,
      noun: { en: name.en[form], 'pt-br': name['pt-br'][form] },
    }
  }
  const noun = TASKS[meta.id]?.kept ?? FACTS
  const said = DIFFERING[meta.id]?.(without - own)
  return own < without
    ? { count: without - own, of: without, lost: true, noun, ...(said && { said }) }
    : { count: own, of: without, lost: false, noun }
}

/** One example as it is drawn, or nothing where a side is not published. */
function drawn(suite: string, tool: string, one: Named): Recorded | undefined {
  const { meta, proof, slug, arm } = one
  const view = itemView(suite, tool, meta.id, slug)
  const own = view?.arms.find((side) => side.arm === arm)
  const before = view?.baseline.text ?? view?.baseline.preview
  const after = own?.text ?? own?.preview
  if (!before || !after) return undefined
  const [left, right] = [toLines(before), toLines(after)]
  let [from, to] = titlesOf(left, right)
  const lost = firstLost(left, arm)
  if (lost >= ROWS - 2) [from, to] = [lost - 2, left.length === right.length ? lost - 2 : to]
  return {
    key: `${meta.id}/${slug}`,
    label: one.label,
    command: one.command,
    page: {
      file: one.label,
      stretches: [{ kind: 'changed', before: shownLines(left, from, arm), after: shownLines(right, to) }],
    },
    change: proof.change,
    tone: toneOfProof(proof),
    facts: factsOf(one),
    href: proof.href,
  }
}

const marks = ({ page }: Recorded): boolean =>
  page.stretches.some(
    (stretch) =>
      stretch.kind === 'changed' && stretch.before.some(({ runs }) => runs.some(({ over }) => over)),
  )

const reads = ({ page }: Recorded): boolean =>
  page.stretches.some((stretch) => stretch.kind === 'changed' && rowsOf(stretch.before) >= LEAST)

type Order = (a: Named, b: Named) => number

const by =
  (...keys: ((one: Named) => number)[]): Order =>
  (a, b) => {
    for (const key of keys) {
      const gap = key(a) - key(b)
      if (gap !== 0) return gap
    }
    return 0
  }

/** The first `count` examples of different names that read at a glance, or that read at all. */
function taken(
  list: Named[],
  count: number,
  draw: (one: Named) => Recorded | undefined,
  fits: (one: Recorded) => boolean,
  except: Set<string>,
): Recorded[] {
  const out: Recorded[] = []
  const spare: Recorded[] = []
  const names = new Set(except)
  let tries = 0
  for (const one of list) {
    if (out.length === count || tries === TRIES) break
    if (names.has(one.label)) continue
    tries++
    const example = draw(one)
    if (!example) continue
    if (fits(example) && reads(example)) {
      out.push(example)
      names.add(one.label)
    } else if (fits(example)) spare.push(example)
  }
  for (const example of spare) {
    if (out.length === count) break
    if (!names.has(example.label)) {
      out.push(example)
      names.add(example.label)
    }
  }
  return out
}

/** Two examples that win and one that loses, out of everything recorded without and with a tool. */
function chosen(suite: string, tool: string): Recorded[] {
  const all = named(foundOf(suite, tool))
  const counted = all.filter(({ proof }) => !proof.wanted || proof.wanted >= 2)
  const pool = counted.length > 0 ? counted : all
  const wins = pool
    .filter(({ proof }) => proof.change <= -5 && lostIn(proof) === 0)
    .toSorted(
      by(
        ({ label }) => rankOf(label),
        ({ label }) => (label.includes('.') ? 0 : 1),
        ({ characters }) => misfit(characters),
        ({ proof }) => proof.change,
      ),
    )
  const losses = pool
    .filter(({ proof }) => lostIn(proof) > 0 || proof.change >= 5)
    .toSorted(
      by(
        ({ proof }) => (lostIn(proof) > 0 ? 0 : 1),
        ({ proof }) => (lostIn(proof) >= 0.1 ? 0 : 1),
        ({ characters }) => misfit(characters),
        ({ label }) => rankOf(label),
        ({ proof }) => -lostIn(proof),
      ),
    )
  const draw = (one: Named): Recorded | undefined => drawn(suite, tool, one)
  const won = taken(wins, 2, draw, () => true, new Set())
  const lost = taken(
    losses,
    1,
    draw,
    (one) => !one.facts?.lost || marks(one),
    new Set(won.map(({ label }) => label)),
  )
  return [...won, ...lost]
}

let known: { version: string; tools: Map<string, Recorded[]> } | undefined

/** The recorded examples of a tool, chosen once for each version of the data. */
export function examplesOf(suite: string, tool: string): Recorded[] {
  const version = dataVersion()
  if (known?.version !== version) known = { version, tools: new Map() }
  const key = `${suite}/${tool}`
  if (!known.tools.has(key)) known.tools.set(key, chosen(suite, tool))
  return known.tools.get(key)!
}

import { seriesOf, numbersOf } from './numbers.server.ts'
import { suiteById } from '../suites.ts'
import { answers, judged, speaker } from './answers.server.ts'
import { briefFor } from './briefs.server.ts'
import { perRightOf } from './per-right.ts'
import { releaseOf, releaseWords } from './release.ts'
import { toolUseOf } from './tool-use.ts'
import { versionOf } from './version.ts'
import { evalList, type Eval } from './evals.server.ts'
import { groupOf } from './ledger.server.ts'
import { caseOf } from './store.server.ts'

/** Build a single comparison with every published variant available. */
export function report(meta: Eval) {
  const suite = suiteById(meta.suite)!
  const entry = caseOf(suite, meta.id, meta.tool)!
  const group = groupOf(suite, entry, meta.section === 'jobs' ? 'jobs' : 'pieces', true)
  const [base, ...others] = group.sides
  const main = speaker(suite, group) ?? others[0]!
  const version = entry.publicWith ? undefined : versionOf(entry)
  const reference = group.sides.find((side) => side.role === 'baseline')
  const { facts } = judged({ group, entry, side: main, reference })
  const series = main.lines.map((l) =>
    seriesOf(meta.id, l.part ? l.part === 'checked' : undefined, meta.tool),
  )
  return {
    ...group,
    brief: briefFor(meta.id, meta.tool)!,
    release: releaseWords(suite.tools[meta.tool]?.name ?? meta.tool, releaseOf(entry)),
    versus: facts.versus,
    use: toolUseOf(suite.tools[meta.tool]?.name ?? meta.tool, main, meta.section === 'jobs'),
    perRight: perRightOf(entry.comparisons.find((c) => c.arm === main.arm && c.against === reference?.arm)),
    series,
    meta,
    version,
    base: base!,
    main,
    other: others.filter((s) => s !== main),
    count:
      main.lines[0]?.part || main.lines[0]?.state === 'no-saving-claimed'
        ? entry.items.length
        : (main.lines[0]?.items ?? entry.items.length),
  }
}

/** One self-contained test on a tool or eval page. */
export type Test = ReturnType<typeof report>

/** Order finished tasks first, with the main comparison at the top. */
export function reportFor(suite: string, tool: string) {
  const answer = answers().find((a) => a.tool === tool && a.eval.page.startsWith('/' + suite + '/'))
  if (!answer) return undefined
  const list = evalList().filter((e) => e.suite === suite && e.tool === tool && e.section !== 'instrument')
  const order = [answer.eval.id, ...answer.others.map((e) => e.id)]
  return { answer, tests: list.toSorted((a, b) => order.indexOf(a.id) - order.indexOf(b.id)).map(report) }
}

/** Main comparisons and additional proven gains for the results page. */
export function overview() {
  const list = evalList()
  return answers().map((answer) => {
    const meta = list.find((e) => e.id === answer.eval.id && e.tool === answer.tool)!
    const suite = suiteById(meta.suite)!
    const entry = caseOf(suite, meta.id, meta.tool)!
    const group = groupOf(suite, entry, meta.section === 'jobs' ? 'jobs' : 'pieces')
    const main = group.sides.find((s) => s.arm === answer.arm)!
    const measures = numbersOf(meta.id, meta.tool)!.measures
    const gains = measures.flatMap((m) => {
      const change = m.sides.find((s) => s.arm === answer.arm)?.change
      return change?.verdict === 'improves' &&
        change.typical !== undefined &&
        m.metric !== main.lines[0]?.measures[group.deciding]?.metric
        ? [{ metric: m.metric, name: m.words.name, change: change.typical }]
        : []
    })
    const done = new Set(list.filter((e) => e.section === 'jobs').map((e) => e.id))
    return {
      answer,
      tool: answer.tool,
      group,
      main,
      base: group.sides[0]!,
      gains,
      won: [{ id: meta.id, state: answer.state }, ...answer.others].some(
        (e) => done.has(e.id) && e.state === 'saves-quality-held',
      ),
      output: measures.find((m) => m.metric === 'output tokens')?.sides,
    }
  })
}

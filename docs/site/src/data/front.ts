import type { Group, LedgerSide } from './ledger.ts'
import type { Case, State } from './model.ts'
import { IDLE } from './notes.ts'
import { compareReleases, releaseOf } from './release.ts'
import type { Words } from './status.ts'
import { neverUsed } from './tool-use.ts'

/** One test as a candidate to stand in front for its tool. */
export type Ranked = { group: Group; entry: Case; side: LedgerSide; reference?: LedgerSide }

/** A test with fewer independent items than this cannot reach a verdict. */
export const ENOUGH = 6

/** From the least to the most favourable, so that a tie never picks the better looking result. */
export const SEVERITY: State[] = [
  'costs-more',
  'saves-quality-lost',
  'no-data',
  'no-change',
  'too-few-to-tell',
  'saving-not-proven',
  'saves-quality-not-proven',
  'saves-quality-not-measured',
  'saves-quality-held',
  'no-saving-claimed',
]

/** The rule that picks the test in front of a tool, in the order it is applied, as docs/METHOD.md says. */
export const FRONT_RULE: Words[] = [
  {
    en: 'The tool was used in at least one run.',
    'pt-br': 'A ferramenta foi usada em pelo menos uma execução.',
  },
  {
    en: `The test can reach a verdict: at least ${ENOUGH} independent items, counted among the items with a quality check when some have none.`,
    'pt-br': `O teste pode chegar a um veredito: pelo menos ${ENOUGH} casos independentes, contados entre os que tiveram a qualidade conferida quando alguns não tiveram.`,
  },
  {
    en: 'It has whole jobs, and their results were checked.',
    'pt-br': 'Tem tarefas inteiras, e os resultados foram conferidos.',
  },
  {
    en: 'It tests a newer version of the tool.',
    'pt-br': 'Testa uma versão mais nova da ferramenta.',
  },
  {
    en: 'It also tries the simplest alternative or a side that does nothing.',
    'pt-br': 'Também testa a alternativa mais simples ou um lado que não faz nada.',
  },
  {
    en: 'It has more independent items.',
    'pt-br': 'Tem mais casos independentes.',
  },
  {
    en: 'Its result is less favourable for the tool.',
    'pt-br': 'O resultado é menos favorável para a ferramenta.',
  },
]

/** Where the method states the rule, under the address of the repository. */
export const FRONT_RULE_PATH = '/blob/main/docs/METHOD.md#which-test-stands-in-front'

/** The independent items of a test, among the checked ones when some have no check; groups count as one. */
export function independentOf(entry: Case, arm: string): number {
  const counted = entry.comparisons
    .filter((comparison) => comparison.arm === arm)
    .flatMap((comparison) =>
      Object.values(comparison.checked?.metrics ?? comparison.metrics).flatMap(
        (metric) => metric.independent ?? [],
      ),
    )
  return counted.length > 0 ? Math.max(...counted) : entry.items.length
}

const triesSimpler = (entry: Case): boolean =>
  entry.arms.some((arm) => arm.role === 'control' || IDLE.test(arm.name))

/** Whole jobs with a verdict about right or wrong. */
export const checkedJobs = ({ group, side }: Ranked): boolean =>
  group.section === 'jobs' && side.lines[0]?.quality?.verdict !== undefined

const enough = (test: Ranked): boolean => independentOf(test.entry, test.side.arm) >= ENOUGH

/** Negative when the first test should stand in front of the second. */
export function byFront(a: Ranked, b: Ranked): number {
  const before: ((test: Ranked) => number)[] = [
    (test) => (neverUsed(test.side) ? 1 : 0),
    (test) => (enough(test) ? 0 : 1),
    (test) => (checkedJobs(test) ? 0 : 1),
  ]
  const after: ((test: Ranked) => number)[] = [
    (test) => (triesSimpler(test.entry) ? 0 : 1),
    (test) => -independentOf(test.entry, test.side.arm),
    (test) => SEVERITY.indexOf(test.side.lines[0]?.state ?? 'no-data'),
    (test) => -(test.side.lines[0]?.measures[test.group.deciding]?.change ?? 0),
    (test) => test.entry.order,
  ]
  const first = before.map((step) => step(a) - step(b)).find((gap) => gap !== 0)
  if (first !== undefined) return first
  const newer = compareReleases(releaseOf(b.entry).tested, releaseOf(a.entry).tested)
  if (newer !== 0) return newer
  return after.map((step) => step(a) - step(b)).find((gap) => gap !== 0) ?? 0
}

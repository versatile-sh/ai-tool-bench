/** The reasons of the rule in the order in which it asks; the last one is a proven choice. */
export const REASONS = [
  'mixed',
  'too-few',
  'first-part',
  'no-saving',
  'no-quality',
  'fragile',
  'simpler-way',
  'luck',
  'loses-in-whole-jobs',
  'candidate',
  'not-held-in-whole-jobs',
  'ours-fewer-right',
  'ours-not-beside',
  'better-side',
  'ours-waits',
  'named-loss',
  'proven',
]

/** One invented choice about a side of a test. Only the names of the tests and sides are real. */
export const choice = (id: string, about: string | undefined, side: string, tool: string, more: object) =>
  Object.assign(
    {
      test: id,
      function: about,
      side,
      tool,
      tool_version: '1.0.0',
      input: tool,
      tool_hash: 'f00',
      families: [],
    },
    { examples: 9, against: 'raw', change_pct: -30, ci95_pct: [-40, -20], corrected_p: 0.01, state: 'off' },
    { metric: 'tokens', reason: 'candidate', why: 'A sentence.', added_ms: null },
    more,
  )

/** An invented way without a tool: the same form without the fields of a tool. */
export const way = (id: string, about: string, side: string, plain: string, more: object) =>
  choice(id, about, side, '', { tool: undefined, tool_version: undefined, input: undefined, plain, ...more })

/** A table of choices as the benchmark writes it to results/best.json. */
export const tableOf = (choices: object[], plain: object[] = [], pasted: object[] = []) => ({
  schema: 'ai-tool-bench-best/1',
  version: 'a-test',
  kind: 'measured',
  from: 'a test',
  questions: choices.length + plain.length,
  reasons: REASONS,
  missing: ['Nobody tried it on another computer.'],
  plain,
  choices,
  pasted,
})

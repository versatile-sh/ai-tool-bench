import { PER_RIGHT_VERDICTS } from '../data/model.ts'

type Schema = Record<string, unknown>

const text = (description: string): Schema => ({ type: 'string', description })
const number = (description: string): Schema => ({ type: 'number', description })
const whole = (description: string): Schema => ({ type: 'integer', minimum: 0, description })
const yes = (description: string): Schema => ({ type: 'boolean', description })
const link = (description: string): Schema => ({ type: 'string', format: 'uri', description })
const one = (values: string[], description: string): Schema => ({ enum: values, description })
const list = (items: Schema, description: string): Schema => ({ type: 'array', items, description })
const ref = (name: string): Schema => ({ $ref: `#/$defs/${name}` })
const or = (first: Schema, description: string): Schema => ({
  description,
  anyOf: [first, ref('not_measured')],
})

/** An object that holds exactly these fields; a name that ends with `?` may be absent. */
function shape(description: string, fields: Record<string, Schema>): Schema {
  const entries = Object.entries(fields)
  return {
    type: 'object',
    description,
    properties: Object.fromEntries(entries.map(([name, field]) => [name.replace(/\?$/, ''), field])),
    required: entries.flatMap(([name]) => (name.endsWith('?') ? [] : [name])),
    additionalProperties: false,
  }
}

const VERDICTS = ['yes', 'no', 'unproven', 'almost-none', 'compared', 'self-check', 'never-used', 'no-result']
const STATES = [
  'saves-quality-held',
  'saves-quality-lost',
  'saves-quality-not-proven',
  'saves-quality-not-measured',
  'saving-not-proven',
  'too-few-to-tell',
  'no-change',
  'costs-more',
  'no-data',
  'no-saving-claimed',
]
const MEASURED = [
  'improves',
  'worsens',
  'not proven',
  'no change',
  'no data',
  'too few to tell',
  'not asked',
  'no verdict',
]
const CHECKED = ['better', 'held', 'worse', 'not proven', 'not asked']
const ENDS = ['less', 'same', 'more', 'not-compared']

const head = (kind: string): Record<string, Schema> => ({
  form: { const: 'bench-data/1', description: 'The name and version of this form.' },
  kind: { const: kind },
  schema: link('This document.'),
  data_version: text('Changes whenever a result changes. Compare it to know whether a copy is old.'),
  revision: or(text('The id of a commit.'), 'The commit of the repository that these numbers come from.'),
  licence: text('The licence of these numbers.'),
})

const firstPart = shape('Only while the recording goes on. The answer can still change.', {
  pairs: whole('Pairs of runs that are in. One pair is a job without and with the tool.'),
  of: whole('Pairs that there will be.'),
})

const answer = (more: Record<string, Schema> = {}): Schema =>
  shape('What the test answers, in the words of its page.', {
    id: one(VERDICTS, 'The verdict. `meanings.verdicts` of the index says what each one claims.'),
    'tone?': one(
      ['good', 'even', 'bad', 'none'],
      'The colour of the answer on the pages: green, yellow, red or grey. `meanings.tones` of the index explains it. Absent where the test judges no tool.',
    ),
    'with_a_catch?': yes('Only beside `good`: whether something small stands against it.'),
    word: ref('words'),
    sentence: ref('words'),
    'first_part?': firstPart,
    ...more,
  })

const range = { type: 'array', items: { type: 'number' }, minItems: 2, maxItems: 2 }

const measure: Record<string, Schema> = {
  measure: text('The id of a measure; `measures` of the test names it.'),
  examples: whole('Examples with a value on both sides.'),
  left_out: whole('Examples without a value on one side.'),
  without_total: or(number('A sum.'), 'All examples added up on the side that is compared with.'),
  with_total: or(number('A sum.'), 'All examples added up on this side.'),
  change_pct: or(
    number('Per cent; below zero is less.'),
    'The second total against the first one. The pages show this number first.',
  ),
  verdict: one(
    MEASURED,
    'Whether the difference is more than chance. `meanings.measure_verdicts` explains it.',
  ),
  middle_change_pct: or(
    number('Per cent.'),
    'The change of the example in the middle, all of them in order.',
  ),
  examples_less: whole('Examples whose value is lower on this side.'),
  examples_same: whole('Examples with the same value on both sides.'),
  examples_more: whole('Examples whose value is higher on this side.'),
  independent_examples: whole('Families of examples. Examples that resemble each other are one family.'),
  typical_change_pct: or(number('Per cent.'), 'The change of a typical example, each family counted once.'),
  typical_range_pct: or(
    { type: 'array', items: { type: 'number' }, minItems: 2, maxItems: 2 },
    'Where the true typical change probably lies, from low to high. With zero inside, it may be chance.',
  ),
  independent_better: or(whole('Families.'), 'Families that are better on this side.'),
  independent_same: or(whole('Families.'), 'Families that are equal.'),
  independent_worse: or(whole('Families.'), 'Families that are worse on this side.'),
  holds_without_any_one: or(
    { type: 'boolean' },
    'Whether the verdict stays when any single example is left out.',
  ),
}

const facts = or(
  ref('facts'),
  'What a program still finds in the text of this side: names, numbers and messages of the whole text.',
)

const result: Record<string, Schema> = {
  side: text('The side that is judged, by its id in `sides`.'),
  against: text('The side that it is compared with, by its id in `sides`.'),
  main: yes('Whether this side speaks for the tool.'),
  state: one(STATES, 'What the comparison says. `meanings.states` of the index explains it.'),
  facts,
  checks: list(
    shape('One check of the work.', {
      check: text('What is checked.'),
      without: ref('passed'),
      with: ref('passed'),
      verdict: one(
        CHECKED,
        'Whether this side does as well as the other one. `meanings.check_verdicts` explains it.',
      ),
    }),
    'Every check of the work, both sides. The first one decides whether the work stays as good, the others are counted apart.',
  ),
  measures: list(ref('measure'), 'Every measure, the main one first.'),
  groups: list(
    shape('The same numbers for one group of examples, such as small projects.', {
      group: text('The name of the group.'),
      facts,
      measures: list(ref('measure'), 'Every measure of the group.'),
    }),
    'Empty when the test has no groups.',
  ),
  'per_right_job?': list(
    shape('What one right job takes. Jobs that failed are paid as well.', {
      measure: one(['cost', 'time', 'tokens'], 'What is counted.'),
      unit: text('Its unit.'),
      without: or(number('A value.'), 'For one right job on the side that is compared with.'),
      with: or(number('A value.'), 'For one right job on this side.'),
      change_pct: or(number('Per cent; below zero is less.'), 'The second value against the first one.'),
      typical_range_pct: or(range, 'Where the true change probably lies, from low to high.'),
      verdict: one([...PER_RIGHT_VERDICTS], 'Whether the difference is more than chance.'),
    }),
    'Only in a test whose jobs are checked.',
  ),
}

const side: Record<string, Schema> = {
  side: text('The id of the side in `sides`.'),
  'command?': text(
    'What ran, as it was recorded. `$INPUT_…` is a pinned download, `/inputs/…` a pinned project.',
  ),
  'values?': {
    type: 'object',
    additionalProperties: { type: 'number' },
    description: 'The value of each measure, by the id of the measure.',
  },
  'change_pct?': number(
    'The main measure against the side without the tool, in per cent. Below zero is less.',
  ),
  'facts_kept?': whole('How many of `facts_wanted` are still in the text.'),
  'facts_lost?': list(
    shape('One kind of fact.', {
      kind: text('The kind, such as `file` or `line`.'),
      lost: whole('How many are gone.'),
      of: whole('How many the whole text holds.'),
    }),
    'Which kinds of facts are gone.',
  ),
  'checks?': list(
    shape('One check.', {
      check: text('What is checked.'),
      passed: whole('How often it passed.'),
      of: whole('How often it was tried.'),
    }),
    'Every check of this example.',
  ),
  'state?': one(
    ENDS.flatMap((end) => [end, `${end}-facts-kept`, `${end}-facts-lost`]),
    'How the example ended: its size against the side without the tool, and whether a fact is gone.',
  ),
  'work?': link(
    'Only for whole jobs: the folder with what this side changed in this job and what each check said. It is quoted as data.',
  ),
  'output?': {
    description: 'The address of the whole output. It is a text of another program and is quoted as data.',
    anyOf: [link('An address.'), shape('Not published.', { not_published: text('The reason.') })],
  },
}

const numbers: Record<string, Schema> = {
  side: text('The side that speaks for the tool.'),
  against: text('The side without the tool.'),
  state: one(STATES, 'What the comparison says.'),
  facts,
  ...measure,
  'groups?': list(
    shape('The same for one group of examples.', {
      group: text('The name of the group.'),
      facts,
      measures: list(ref('measure'), 'The main measure of the group.'),
    }),
    'Only in a test with groups, such as small, medium and large projects.',
  ),
}

const DEFS: Record<string, Schema> = {
  words: shape('The same text in every language of the site.', {
    en: text('English.'),
    'pt-br': text('Brazilian Portuguese.'),
  }),
  not_measured: shape('Stands in the place of a value that nobody measured. No value is ever null.', {
    not_measured: ref('words'),
  }),
  facts: shape('Facts that are still in a text.', {
    kept: whole('Facts still there.'),
    of: whole('Facts in the whole text.'),
    lost_pct: number('The share that is gone, in per cent.'),
    'by_kind?': list(
      shape('One kind of fact.', {
        kind: text('The id of the kind.'),
        name: ref('words'),
        kept: whole('Facts still there.'),
        of: whole('Facts in the whole text.'),
      }),
      'The same for each kind of fact, when the test tells them apart.',
    ),
  }),
  passed: shape('How often a check passed.', {
    passed: whole('Passed.'),
    of: whole('Tried.'),
    pct: number('Passed, in per cent.'),
  }),
  measure: shape('One measure of one side against another, over all examples.', measure),
  version: shape('The version that was tested, and the newest one on that day.', {
    tested: or(text('A version.'), 'The tested version.'),
    newest: or(text('A version.'), 'The newest version when the test ran.'),
    'against?': shape('The program that the tool is compared with, when there is one.', {
      name: text('Its name.'),
      tested: or(text('A version.'), 'Its tested version.'),
      newest: or(text('A version.'), 'Its newest version when the test ran.'),
    }),
  }),
  gap: shape('Something that nobody measured yet.', {
    measure: text('The id of the measure.'),
    name: ref('words'),
    why: ref('words'),
  }),
  numbers: shape('The main side against the work without the tool, in the main measure.', numbers),
  verdict: answer(),
}

const toolFields: Record<string, Schema> = {
  id: text('The id of the tool in every file.'),
  name: text('The name of the tool.'),
  does: ref('words'),
  category: ref('words'),
  project: or(link('An address.'), 'The page of the project that makes the tool.'),
  version: shape('The versions.', {
    tested: or(text('A version.'), 'The tested version.'),
    newest: or(text('A version.'), 'The newest version when the test ran.'),
  }),
  answer: answer({ 'test?': text('The test that this answer comes from.') }),
  pages: ref('words'),
}

const judged: Record<string, Schema> = {
  side: text('What ran, by its id in the test.'),
  side_name: ref('words'),
  against: text('The side without a tool, by its id in the test.'),
  state: one(
    ['on', 'off', 'named_loss'],
    '`on` only when every question of the rule is answered with yes. `named_loss`: only a person who accepts the loss that `why` names may turn it on.',
  ),
  reason: text('The first question that is answered with no, by its id in `rule.questions`, or `proven`.'),
  word: ref('words'),
  why: ref('words'),
  'missing?': ref('words'),
  questions_passed: whole('How many questions of the rule are answered with yes before the first no.'),
  metric: or(
    text('The `tokens` to read, or the `cost in dollars` of a job that an AI does.'),
    'What the change is of.',
  ),
  change_pct: or(number('Per cent; below zero is less.'), 'All examples together, as the page says it.'),
  typical_change_pct: or(
    number('Per cent; below zero is less.'),
    'The change of a typical example, each family counted once. The rule looks at this one.',
  ),
  typical_range_pct: or(range, 'Where the true typical change probably lies, from low to high.'),
  independent_examples: whole('Families of examples. Examples that resemble each other are one family.'),
  corrected_p: or(
    number('Between 0 and 1.'),
    'How probable it is that luck alone does this, with all questions of the table counted together. The rule asks for less than 0.05.',
  ),
  facts: or(ref('facts'), 'What a program still finds in the shorter text.'),
  whole_jobs: or(text('The id of a test.'), 'The test in which Claude did whole jobs with this version.'),
  added_ms: or(
    shape('Milliseconds.', {
      median: number('In the example in the middle.'),
      p95: number('95 of 100 examples add no more than this.'),
    }),
    'The time that the tool adds to one call.',
  ),
  test: text('The id of the test.'),
  pages: or(ref('words'), 'The page of the test.'),
  data: or(link('An address.'), 'The file of the test with every example.'),
  'behind?': text('The side of the same test that this one does not beat.'),
  'check?': text('What got worse, or is not proven to have stayed.'),
  'confirmed_by?': text('Another test of the same job that proves the same with other examples.'),
  'first_part?': firstPart,
  'not_counted?': ref('words'),
  'kinds?': list(
    shape('One kind of example, with its own numbers.', {
      id: text('Its name in the test.'),
      name: ref('words'),
      state: one(
        ['on', 'off'],
        '`on` only when the whole choice is on and the saving is proven for this kind too.',
      ),
      examples: whole('All examples of this kind.'),
      examples_less: whole('Examples with a smaller number with the tool.'),
      independent_examples: whole('Families of examples. Examples that resemble each other are one family.'),
      typical_change_pct: or(number('Per cent; below zero is less.'), 'The change of a typical example.'),
      typical_range_pct: or(range, 'Where the true typical change probably lies, from low to high.'),
      corrected_p: or(
        number('Between 0 and 1.'),
        'How probable it is that luck alone does this, with all kinds of the test counted together.',
      ),
    }),
    'The kinds of example inside the test. One that is `off` takes its part away from a choice that is `on`.',
  ),
}

const choice: Record<string, Schema> = {
  tool: text('The id of the tool. A simple way with a program of its own, such as jq, is a tool here too.'),
  name: text('The name of the tool.'),
  tool_version: text('The version that was tested. The choice says nothing about another one.'),
  ...judged,
}

const known = (description: string): Schema =>
  shape(description, {
    id: one(
      ['proven', 'named-loss', 'none-proven', 'nothing-saves', 'not-tested'],
      'A tool is proven; one saves for a person who accepts its named loss; none is proven yet; no tested tool saves; nothing was tested.',
    ),
    word: ref('words'),
  })

const simplerWay: Record<string, Schema> = {
  side: text('The id of the side in `sides` of the test.'),
  name: ref('words'),
  'command?': text('What ran on the first example.'),
  measure: text('The id of the main measure of the test.'),
  change_pct: number(
    'All examples added up, against the work without a tool, in per cent. Below zero is less.',
  ),
  examples_less: whole('Examples whose value is lower this way.'),
  examples_same: whole('Examples with the same value.'),
  examples_more: whole('Examples whose value is higher this way.'),
  facts,
  verdict: or(
    { enum: MEASURED },
    'Whether the difference is more than chance. `meanings.measure_verdicts` explains it.',
  ),
  sentence: ref('words'),
}

const simplerWays = or(
  list(ref('simpler_way'), 'Every simpler way.'),
  'What everybody can do without the tool, on the same examples. Compare the tool with it first.',
)

const taken = (description: string): Schema =>
  shape(description, {
    value: number('The value, in the unit of the row.'),
    'of?': number('The whole that the value is a part of.'),
    'from_the_cache_pct?': number('How much of the text the AI had received before, in per cent.'),
    'wrong_statements?': number('Wrong statements in one answer, on average.'),
  })

const phases = (description: string): Schema =>
  shape(description, {
    waiting: whole('Waiting for the first piece of each reply.'),
    model_at_work: whole('The model reasons and writes.'),
    tools: whole('Commands and tools run.'),
    rest: whole('The rest.'),
    'reasoning_at_most?': whole(
      'At most this much of the time at work was reasoning. It is no part of the sum.',
    ),
  })

const summary = or(
  list(
    shape('One measure.', {
      measure: text('The id of the measure.'),
      name: ref('words'),
      unit: text('The unit of both values.'),
      without: taken('Without the tool.'),
      with: taken('With the tool.'),
      difference: ref('words'),
      judged: one(
        ['better', 'worse', 'same', 'may-be-chance', 'no-verdict'],
        'Whether the side with the tool is better. `may-be-chance` means that nothing is proven, `no-verdict` that the test shows the numbers and claims nothing about them.',
      ),
    }),
    'Every measure with a number.',
  ),
  'The table of measures on the page: one example on average; where something is checked, all tries or facts added up.',
)

const FILES: Record<string, Schema> = {
  best: shape('Which tool is best for which job today, and why.', {
    ...head('best'),
    about: ref('words'),
    pages: ref('words'),
    made_from: shape('The file of the benchmark that holds the decisions. This one only adds words.', {
      file: text('Its place in the repository.'),
      version: text('Changes with every result that it is made from.'),
      from: text('What it was made from.'),
    }),
    rule: shape('The one rule for every tool.', {
      asked_together: whole(
        'How many tools, settings and ways were tested at once; luck is ruled out for all together.',
      ),
      questions: list(
        shape('One question. The first no decides.', {
          reason: text('The id that a no gives to the choice.'),
          asks: ref('words'),
        }),
        'The questions in their order.',
      ),
    }),
    whole_jobs_at_most: or(
      shape('In per cent of the price of one job, without a tool.', {
        says: ref('words'),
        because: ref('words'),
        follows: ref('words'),
        recordings: list(
          shape('One recording of whole jobs.', {
            test: text('The id of the test.'),
            name: ref('words'),
            usual_jobs: yes('True for jobs that were made for no command in particular.'),
            sessions: whole('The jobs that were counted, all done without a tool.'),
            read_pct: number('What everything that Claude read makes of the price.'),
            saved_at_most_pct: number('What all shorter ways without a loss can save together.'),
            no_shorter_way: list(
              shape('One command.', {
                command: text('Its name.'),
                at_most_pct: number('What its output makes of the price, at most. The shares can overlap.'),
              }),
              'The commands without a shorter way that keeps everything, the largest first.',
            ),
          }),
          'Every recording that was counted.',
        ),
        counted_in: link(
          'How it was counted, with the choices that make the number too large rather than too small.',
        ),
      }),
      'How much a whole job can save at most when every output is as short as it can be without a loss.',
    ),
    without_a_tool: list(
      shape('One job.', {
        function: text('The id of the job in the benchmark.'),
        name: ref('words'),
        'command?': text('The command that people know the job by.'),
        answer: known('What is known about the best way today.'),
        ways: list(ref('way'), 'Every way that was tested, the one that came furthest first.'),
      }),
      'The jobs that already get shorter with nothing installed, by the same rule. What helps most comes first. Empty while the benchmark names no such way.',
    ),
    jobs: list(
      shape('One job.', {
        function: text('The id of the job in the benchmark.'),
        name: ref('words'),
        category: ref('words'),
        'command?': text('The command that people know the job by.'),
        answer: known('What is known about the job today.'),
        proven: list(ref('choice'), 'The proven tools. Empty when none is.'),
        closest: or(
          ref('choice'),
          'The tool that answered the most questions with yes, of those that save or that nobody can judge yet.',
        ),
        choices: list(ref('choice'), 'Every tool and setting that was tested on the job.'),
      }),
      'Every job with a test of its own.',
    ),
    mixed: list(ref('choice'), 'Tests that mix several jobs. They choose nothing for a single one.'),
    pasted: list(
      { anyOf: [ref('pasted_choice'), ref('pasted_way')] },
      'What is done with a text that a person pastes, from a recording with exactly such a text. No command prints it, so these are no jobs of a command.',
    ),
    still_open: list(ref('words'), 'What nobody measured yet, for any choice.'),
    not_tested: list(
      shape('One tool.', {
        tool: text('The id of the tool.'),
        name: text('Its name.'),
        does: ref('words'),
        answer: known('Always `not-tested`.'),
        pages: ref('words'),
      }),
      'Tools that wait for their first test.',
    ),
  }),
  index: shape('What there is: every tool, test and skill with its answer.', {
    ...head('index'),
    about: ref('words'),
    addresses: {
      type: 'object',
      additionalProperties: { type: 'string' },
      description: 'Where every other file is. `{tool}` and `{test}` stand for an id.',
    },
    meanings: {
      type: 'object',
      additionalProperties: { type: 'object', additionalProperties: ref('words') },
      description: 'What each word in these files claims.',
    },
    tools: list(
      shape('One tool.', {
        ...toolFields,
        tests: list(text('The id of a test.'), 'The tests of the tool that have a result.'),
        data: link('The file of the tool.'),
      }),
      'Every tool, the measured ones first.',
    ),
    tests: list(
      shape('One test.', {
        id: text('The id of the test.'),
        tool: text('The id of its tool.'),
        name: ref('words'),
        examples_count: whole('How many examples it has.'),
        answer: ref('verdict'),
        simpler_ways: simplerWays,
        pages: ref('words'),
        data: link('The file of the test.'),
      }),
      'Every test with a result.',
    ),
    skills: list(
      shape('One skill of an author.', {
        id: text('The id of the skill.'),
        name: text('Its name.'),
        author: text('Who wrote it.'),
        does: ref('words'),
        decides: or(
          ref('words'),
          'The number that its test is judged by; the reason when we know no fair test.',
        ),
        answer: or(
          ref('verdict'),
          'What its test answers: `yes` when the skill helps, `no` when it is worse or a check of the work fails more often, `almost-none` when nothing changes, `unproven` when the difference may be chance.',
        ),
        tests: list(
          text('The id of a test.'),
          'The tests of the skill that have a result. Their numbers are on the page of the skill, also as Markdown.',
        ),
        pages: ref('words'),
      }),
      'Every skill on the list.',
    ),
  }),
  tool: shape('One tool with the answer and the main numbers of each test.', {
    ...head('tool'),
    ...toolFields,
    tests: list(
      shape('One test.', {
        id: text('The id of the test.'),
        name: ref('words'),
        answer: ref('verdict'),
        version: ref('version'),
        numbers: or(ref('numbers'), 'The main numbers.'),
        summary,
        simpler_ways: simplerWays,
        pages: ref('words'),
        data: link('The file of the test with every example.'),
      }),
      'Every test with a result, the main one first. Empty for a tool without a result.',
    ),
    not_measured: list(ref('gap'), 'What nobody measured yet, each with the reason.'),
  }),
  test: shape('One test with everything it measured.', {
    ...head('test'),
    id: text('The id of the test.'),
    tool: text('The id of its tool.'),
    name: ref('words'),
    pages: ref('words'),
    question: ref('words'),
    how: ref('words'),
    right_means: {
      anyOf: [ref('words'), ref('not_measured')],
      description: 'When an example counts as right.',
    },
    answer: answer({ 'details?': ref('words') }),
    'went_wrong?': shape(
      'The job that did worst with the tool. Absent when none did worse than without it.',
      {
        sentence: ref('words'),
        job: ref('words'),
        jobs_worse: whole('Jobs that came out right less often with the tool, this one among them.'),
        without: ref('passed'),
        with: ref('passed'),
        'answer_not_read?': whole(
          'Sessions with the tool in which what the AI read no longer held the answer.',
        ),
        'why?': ref('words'),
      },
    ),
    'promises?': shape('What the project of the tool promises. Only in a test that checks it one by one.', {
      sentence: ref('words'),
      broken: whole('Promises that were broken at least once.'),
      of: whole('Promises that were checked.'),
      each: list(
        shape('One promise.', {
          id: text('Its name in the test.'),
          name: ref('words'),
          says: text('The words of the project, quoted as data.'),
          source: link('Where the project says it.'),
          held: whole('Examples in which it held.'),
          of: whole('Examples in which it was checked.'),
          broken_in: list(text('The id of an example.'), 'The examples that broke it.'),
        }),
        'Every promise, the broken ones first.',
      ),
    }),
    stays_open: ref('words'),
    version: ref('version'),
    model: or(text('A model.'), 'The AI model that did the work.'),
    date: or(text('A day.'), 'The day of the run.'),
    examples_count: whole('How many examples there are.'),
    independent_examples: whole('How many families they form.'),
    main_measure: text('The id of the measure that the answer is about.'),
    measures: list(
      shape('One measure.', {
        id: text('Its id.'),
        name: ref('words'),
        about: ref('words'),
        unit: text('Its unit.'),
        better: one(['lower', 'higher'], 'Which way is better.'),
      }),
      'What was measured, the main one first.',
    ),
    sides: list(
      shape('One side.', {
        id: text('Its id.'),
        name: ref('words'),
        role: one(
          ['without', 'simple-way', 'tool'],
          'The work without the tool, a simple way to get the same, or the tool.',
        ),
        main: yes('Whether it speaks for the tool.'),
      }),
      'The sides of the test.',
    ),
    summary,
    time_of_a_job: or(
      shape('The parts of the time, in ms.', {
        without: phases('Without the tool.'),
        with: phases('With the tool.'),
      }),
      'Where the time of one job went, on average.',
    ),
    commands: or(
      shape('Both commands.', { without: text('Without the tool.'), with: text('With the tool.') }),
      'What ran on the first example, without the steps that prepared the recording.',
    ),
    simpler_ways: simplerWays,
    results: list(
      shape('One side against another, over all examples.', result),
      'The main side against the work without the tool comes first.',
    ),
    not_measured: list(ref('gap'), 'What this test has no number for, each with the reason.'),
    limits: {
      anyOf: [ref('words'), ref('not_measured')],
      description: 'What the result does not say.',
    },
    repeat: shape('How to get the same numbers again.', {
      command: text('Run it in a copy of the repository.'),
      repository: link('The repository.'),
      needs: ref('words'),
      'note?': ref('words'),
    }),
    files: shape('The files in the repository.', {
      result: link('Every number.'),
      case: link('The test as it is described.'),
      report: link('The report as text.'),
      'record?': link(
        'Only for whole jobs: one row for each session, with its price, its time, its checks and its last message.',
      ),
    }),
    inputs: list(
      shape('One download, at a fixed version.', {
        name: text('Its name in the test.'),
        'url?': link('Where it comes from.'),
        'pin?': text('Its commit or checksum.'),
      }),
      'What the test needs.',
    ),
    left_out_of_examples: list(
      shape('One field.', { field: text('Its name.'), why: ref('words') }),
      'Fields that no example of this test has, each with the reason.',
    ),
    examples: list(
      shape('One example, both sides.', {
        id: text('Its id.'),
        name: text('The command, the file or the job.'),
        family: text('Examples with the same family resemble each other and count once.'),
        'group?': text('Its group.'),
        'note?': text('What the test says about it.'),
        'page?': link('The page with both whole outputs beside each other.'),
        'facts_wanted?': whole('Facts in the whole text.'),
        without: ref('side'),
        with: list(ref('side'), 'Every other side.'),
      }),
      'Every example of the test.',
    ),
  }),
}

/** The form of every file for programs, as a JSON Schema that says what each field means. */
export const schemaOf = (address: string): Schema => ({
  $schema: 'https://json-schema.org/draft/2020-12/schema',
  $id: address,
  title: 'bench-data/1',
  description:
    'The files of bench.versatile.sh for programs. Each one names its form and its kind. A field that changes its meaning or goes away gives a new number in the address.',
  oneOf: Object.keys(FILES).map((kind) => ({ $ref: `#/$defs/${kind}_file` })),
  $defs: {
    ...DEFS,
    side: shape('One side of one example.', side),
    choice: shape('One tool in one test, and whether to call it.', choice),
    way: shape('One way without any tool in one test, and what the rule says about it.', {
      way: ref('words'),
      ...judged,
    }),
    pasted_choice: shape('One tool for one pasted text.', {
      function: text('The id of the job.'),
      ...choice,
    }),
    pasted_way: shape('One way without any tool for one pasted text.', {
      function: text('The id of the job.'),
      way: ref('words'),
      ...judged,
    }),
    simpler_way: shape('A way to the same without the tool, on the same examples.', simplerWay),
    ...Object.fromEntries(Object.entries(FILES).map(([kind, file]) => [`${kind}_file`, file])),
  },
})

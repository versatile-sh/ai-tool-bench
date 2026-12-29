import { best, type JobRow, type Limit, type Row } from '../../app/components/best/data.server.ts'
import { atMost, JOB_KINDS, KNOWN, knownWords } from '../../app/components/best/words.ts'
import { COST } from '../data/choices.ts'
import type { Words } from '../data/status.ts'
import { testData } from './address.ts'
import { headOf } from './head.server.ts'
import { full, pagesOf } from './origin.ts'
import { absent, both } from './say.ts'
import { tenth } from './sums.ts'
import { NO_PUBLIC_VERSION } from './test.server.ts'

export const BEST_ABOUT: Words = {
  en: 'Which tool is best for which job, and why. A tool is proven for a job only after every question of one rule is answered with yes. For every other job the closest tool stands there, with what is missing first. A tool with a named loss is called only by a person who accepts that loss.',
  'pt-br':
    'Qual ferramenta é melhor para qual tarefa, e por quê. Uma ferramenta só é comprovada para uma tarefa depois que todas as perguntas de uma regra têm sim como resposta. Para as outras tarefas está a mais próxima, com o que falta primeiro. Uma ferramenta com perda nomeada só é chamada por quem aceita essa perda.',
}

const NO_PAGE = absent(
  'This site has no page for the test yet.',
  'Este site ainda não tem uma página para o teste.',
)
const NO_SUM = absent(
  'The page of the test has no sum of all examples for it.',
  'A página do teste não tem a soma de todos os exemplos para isto.',
)
const NO_METRIC = absent(
  'The test has no number to compare yet.',
  'O teste ainda não tem um número para comparar.',
)
const NO_CHANGE = absent(
  'Too few independent examples for a typical change.',
  'Poucos exemplos independentes para uma mudança típica.',
)
const NOT_ASKED = absent(
  'Not asked: the test mixes several jobs, or it has too few examples.',
  'Não perguntado: o teste mistura várias tarefas, ou tem poucos exemplos.',
)
const NOT_RULED_OUT = absent(
  'Too few independent examples to rule out luck.',
  'Poucos exemplos independentes para descartar a sorte.',
)
const NO_JOBS = absent(
  'Claude did no whole jobs with this version of the tool yet.',
  'O Claude ainda não fez tarefas inteiras com esta versão da ferramenta.',
)
const NOT_TIMED = absent(
  'The time that the tool adds to one call was not measured yet.',
  'O tempo que a ferramenta soma a uma chamada ainda não foi medido.',
)
const NO_JOBS_THIS_WAY = absent(
  'Claude did no whole jobs this way yet.',
  'O Claude ainda não fez tarefas inteiras deste jeito.',
)
const NOT_TIMED_THIS_WAY = absent(
  'How long the call takes this way was not measured yet.',
  'Quanto tempo a chamada leva deste jeito ainda não foi medido.',
)
const NOT_COUNTED = absent(
  'This site has no count of what is lost in this test yet.',
  'Este site ainda não tem uma contagem do que se perde neste teste.',
)
const NONE_SAVES = absent(
  'No tested tool saves 1% or more.',
  'Nenhuma ferramenta testada economiza 1% ou mais.',
)
const ONLY_WITH_LOSS = absent(
  'Every tested tool that saves makes the work worse, or nobody can rule that out.',
  'Toda ferramenta testada que economiza piora o trabalho, ou ninguém consegue descartar isso.',
)
const CHECKS_ANSWERS = absent(
  'An AI works in this test itself, and what it answers is checked. `checks` in the file of the test holds the counts.',
  'Neste teste trabalha uma IA, e o que ela responde é conferido. `checks` no arquivo do teste tem as contagens.',
)
const OWN_JOBS = absent(
  'An AI works in this test itself. `reason` says what it still lacks.',
  'Neste teste trabalha uma IA. `reason` diz o que ainda falta.',
)

const NO_LIMIT = absent(
  'Nobody counted yet how much a whole job can save at most.',
  'Ninguém contou ainda quanto uma tarefa inteira pode poupar no máximo.',
)

const NO_PARTS = absent(
  'Nobody counted this for the recording yet.',
  'Ninguém contou isso para esta gravação ainda.',
)

/** How much a whole job can save at most, in the sentences of the page and with every number behind them. */
function limitOf({ usual, rows, counted }: Limit) {
  const words = (...parts: ('figure' | 'says' | 'because' | 'soon' | 'follows')[]) =>
    both((language) => {
      const said = atMost(language, usual)
      return parts
        .map((part) => said[part])
        .filter(Boolean)
        .join(' ')
        .replaceAll('`', '')
    })
  return {
    says: words('figure', 'says'),
    because: words('because', 'soon'),
    follows: words('follows'),
    recordings: rows.map(
      ({ test, name, usual: unmade, sessions, read, most, without, parts, soonAfter }) => ({
        test,
        name,
        usual_jobs: unmade,
        sessions,
        read_pct: read,
        saved_at_most_pct: most,
        price_parts_pct: parts ?? NO_PARTS,
        soon_after_another_session: soonAfter
          ? {
              saved_at_most_pct: soonAfter.most,
              price_parts_pct: soonAfter.parts,
            }
          : NO_PARTS,
        no_shorter_way: without.map(({ command, share }) => ({ command, at_most_pct: share })),
      }),
    ),
    counted_in: counted,
  }
}

const partOf = ({ name, part }: Row['parts'][number]) => ({
  id: part.name,
  name,
  state: part.on ? 'on' : 'off',
  examples: part.items,
  examples_less: part.better,
  independent_examples: part.examples,
  typical_change_pct: part.typical ?? NO_CHANGE,
  typical_range_pct: part.range ?? NO_CHANGE,
  corrected_p: part.luck ?? NOT_RULED_OUT,
})

/** What the rule says about one choice, with every number behind it. */
const judged = (row: Row) => {
  const { choice, way, side, test, passed, total, facts, word, why, missing, first, notCounted, parts } = row
  const works = choice.metric === COST
  return Object.assign(
    {
      side: choice.side,
      side_name: side,
      against: choice.against,
      state: choice.on ? 'on' : choice.named ? 'named_loss' : 'off',
      reason: choice.reason,
      word,
      why,
      questions_passed: passed,
      metric: choice.metric ?? NO_METRIC,
      change_pct: total ?? (test ? NO_SUM : NO_PAGE),
      typical_change_pct: choice.typical ?? NO_CHANGE,
      typical_range_pct: choice.range ?? NO_CHANGE,
      independent_examples: choice.examples,
      corrected_p: choice.luck ?? NOT_ASKED,
      facts: facts
        ? {
            kept: facts.kept,
            of: facts.of,
            lost_pct: facts.of > 0 ? tenth((100 * (facts.of - facts.kept)) / facts.of) : 0,
          }
        : works
          ? CHECKS_ANSWERS
          : NOT_COUNTED,
      whole_jobs: choice.wholeJobs ?? (works ? OWN_JOBS : way ? NO_JOBS_THIS_WAY : NO_JOBS),
      added_ms: choice.added ?? (way ? NOT_TIMED_THIS_WAY : NOT_TIMED),
      test: choice.test,
      pages: test ? pagesOf(test.href) : NO_PAGE,
      data: test ? full(testData(test.tool, choice.test)) : NO_PAGE,
    },
    missing && { missing },
    choice.behind && { behind: choice.behind },
    choice.waits && { waits: choice.waits },
    choice.check && { check: choice.check },
    Object.assign(
      {},
      choice.confirmedBy && { confirmed_by: choice.confirmedBy },
      first && { first_part: first },
      notCounted && { not_counted: notCounted },
      parts.length > 0 && { kinds: parts.map(partOf) },
    ),
  )
}

const choiceOf = (row: Row) =>
  Object.assign(
    {
      tool: row.choice.tool,
      name: row.name,
      tool_version: row.unreleased ? NO_PUBLIC_VERSION : row.choice.version,
    },
    judged(row),
  )

const plainOf = ({ id, name, typed, known, closest, rows }: JobRow) =>
  Object.assign({ function: id, name }, typed && { command: typed }, {
    answer: { id: known, word: knownWords(known, closest) },
    ways: rows.map((row) => Object.assign({ way: row.way }, judged(row))),
  })

const jobOf = ({ id, name, kind, typed, known, closest, rows }: JobRow) =>
  Object.assign({ function: id, name, category: JOB_KINDS[kind] }, typed && { command: typed }, {
    answer: { id: known, word: knownWords(known, closest) },
    proven: rows.filter(({ on }) => on).map(choiceOf),
    closest: closest ? choiceOf(closest) : known === 'saves-with-loss' ? ONLY_WITH_LOSS : NONE_SAVES,
    choices: rows.map(choiceOf),
  })

/** Which tool to use for which job, and why, in the words of its page; nothing before the benchmark has decided. */
export function bestFile() {
  const found = best()
  if (!found) return undefined
  return Object.assign(headOf('best'), {
    about: BEST_ABOUT,
    pages: pagesOf('/best'),
    made_from: { file: 'results/best.json', version: found.version, from: found.from },
    rule: { asked_together: found.questions, questions: found.rule },
    whole_jobs_at_most: found.limit ? limitOf(found.limit) : NO_LIMIT,
    without_a_tool: found.plain.map(plainOf),
    jobs: found.jobs.map(jobOf),
    mixed: found.mixed.map(choiceOf),
    pasted: found.pasted.map((row) =>
      Object.assign(
        { function: row.choice.job ?? row.choice.test },
        row.way ? { way: row.way } : {},
        row.way ? judged(row) : choiceOf(row),
      ),
    ),
    still_open: found.open,
    not_tested: found.waiting.map(({ tool, name, what, href }) => ({
      tool,
      name,
      does: what,
      answer: { id: 'not-tested', word: KNOWN['not-tested'] },
      pages: pagesOf(href),
    })),
  })
}

import { scoreOf } from '../../app/components/score/data.server.ts'
import { capital } from '../../app/components/score/words.ts'
import type { Pass } from '../data/model.ts'
import { pledgesOf } from '../data/pledges.ts'
import { int } from '../format.ts'
import { JOBS } from '../i18n/asked.ts'
import { copyOf } from '../i18n/index.ts'
import type { Reader } from './reader.ts'
import { both } from './say.ts'
import { modelOf } from './summary.server.ts'
import { tenth } from './sums.ts'
import type { Known } from './test.server.ts'

/** What the project of a tool promises: how often each promise held, and the examples that broke it. */
export function promisesOf({ entry }: Pick<Known, 'entry'>) {
  const found = pledgesOf(entry)
  if (!found) return undefined
  const { rows, broken } = found
  const of = rows.length
  return {
    sentence: {
      en:
        broken === 0 ? `All ${of} promises held.` : `${broken} of ${of} promises were broken at least once.`,
      'pt-br':
        broken === 0
          ? `As ${of} promessas foram cumpridas.`
          : `${broken} de ${of} promessas foram quebradas pelo menos uma vez.`,
    },
    broken,
    of,
    each: rows.map(({ name, quote, source, passed, total, broken: where }) => ({
      id: name,
      name: both((language) => capital(copyOf[language].ledger.measures[name] ?? name)),
      says: quote,
      source,
      held: passed,
      of: total,
      broken_in: where,
    })),
  }
}

export type Promised = NonNullable<ReturnType<typeof promisesOf>>

/** One promise in a sentence: `Cuts announced: broken in 2 of 22.` */
export const heldLine = ({ language, say, of }: Reader, one: Promised['each'][number]): string =>
  `${one.name[language]}: ${
    one.held < one.of
      ? `${say('broken in', 'quebrada em')} ${of(one.of - one.held, one.of)}`
      : `${say('held in all', 'cumprida em todos os')} ${int(language, one.of)}`
  }.`

const triesOf = ({ passed, total }: Pick<Pass, 'passed' | 'total'>) => ({
  passed,
  of: total,
  pct: total > 0 ? tenth((100 * passed) / total) : 0,
})

/** The job that did worst with the tool, where one came out right less often. A tool that no run used is not blamed. */
export function worstJob({ suite, entry, meta }: Known) {
  const score = modelOf(meta) ? scoreOf(meta) : undefined
  if (!score?.wrong || score.unused) return undefined
  const { job, asks, jobs, without, own, unread, why } = score.wrong
  const tool = suite.tools[entry.tool]?.name ?? entry.tool
  const name = both((language) => {
    const asked = asks === undefined ? undefined : JOBS[asks]?.[language]
    return asked ? `${asked} · ${job}` : job
  })
  const reason =
    unread === undefined
      ? undefined
      : {
          en: `In ${int('en', unread)}, what Claude read no longer held the answer.`,
          'pt-br': `Em ${int('pt-br', unread)}, o que o Claude leu já não trazia a resposta.`,
        }
  const because = why ?? reason
  const said = {
    en: `${jobs === 1 ? 'One job went wrong' : `${int('en', jobs)} jobs did worse. The worst`}: ${name.en}. With ${tool} it was right in ${own.passed} of ${own.total} sessions, without in ${without.passed} of ${without.total}.`,
    'pt-br': `${jobs === 1 ? 'Uma tarefa deu errado' : `${int('pt-br', jobs)} tarefas saíram piores. A pior`}: ${name['pt-br']}. Com ${tool} acertou em ${own.passed} de ${own.total} vezes, sem em ${without.passed} de ${without.total}.`,
  }
  return Object.assign(
    {
      sentence: both((language) => [said[language], because?.[language]].filter(Boolean).join(' ')),
      job: name,
      jobs_worse: jobs,
      without: triesOf(without),
      with: triesOf(own),
    },
    unread !== undefined && { answer_not_read: unread },
    why && { why },
  )
}

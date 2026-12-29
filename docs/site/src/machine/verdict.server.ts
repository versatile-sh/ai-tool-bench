import { briefScoreOf, type Brief } from '../../app/components/score/data.server.ts'
import {
  answerWords,
  capital,
  isOpen,
  isSmall,
  limitsOf,
  sentence,
  sentenceOf,
} from '../../app/components/score/words.ts'
import { timesOf } from '../../app/components/vxc/bars.tsx'
import { races, type Race } from '../../app/components/vxc/data.server.ts'
import { findingsAnswer } from '../../app/components/vxc/findings-answer.ts'
import { RIVAL, TASK } from '../../app/components/vxc/words.ts'
import { evalOf } from '../data/evals.server.ts'
import { decisionWords, firstPartWords, type FirstPart } from '../data/first-part.ts'
import type { Words } from '../data/status.ts'
import { toneOf, type Tone, type Toned } from '../data/tone.ts'
import type { Answer } from '../data/scorecard.ts'
import { situationId, situationOf } from '../data/situation.ts'
import type { Tested } from '../data/tested.ts'
import { int } from '../format.ts'
import { TYPICAL } from '../i18n/asked.ts'
import type { LanguageId } from '../languages.ts'
import { both } from './say.ts'

export type VerdictId =
  | 'yes'
  | 'no'
  | 'unproven'
  | 'almost-none'
  | 'compared'
  | 'self-check'
  | 'never-used'
  | 'no-result'

/**
 * What a test answers, in the word and the sentence of its page; `first_part` while the recording goes on. A test
 * that judges no tool has no colour.
 */
export type Verdict = {
  id: VerdictId
  tone?: Tone
  with_a_catch?: boolean
  /** What stands behind the verdict, and how much was tested for it. */
  situation?: string
  tested?: Tested & { whole_jobs: boolean }
  word: Words
  sentence: Words
  /** What its page says beside the number: why it costs more, or that the AI hardly used the tool. */
  because?: Words
  first_part?: FirstPart
}

/** What each verdict claims, for a reader who sees only its name. */
export const VERDICTS: Record<VerdictId, Words> = {
  yes: {
    en: 'It saves in most examples, and the work stays as good. With a catch, something small is lost, a simpler way does about as well, or it is not proven yet that the work stays as good.',
    'pt-br':
      'Economiza na maioria dos exemplos, e o trabalho continua tão bom. Com ressalva, algo pequeno se perde, um jeito mais simples faz quase igual, ou ainda não está provado que o trabalho continua tão bom.',
  },
  no: {
    en: 'It makes things worse: more to read or a more expensive job in most examples, fewer right answers, or more than a tenth of the facts is lost.',
    'pt-br':
      'Piora: mais para ler ou uma tarefa mais cara na maioria dos exemplos, menos respostas certas, ou mais de um décimo dos fatos se perde.',
  },
  unproven: {
    en: 'No clear gain. The difference may be chance, or a saving is proven but something is lost or the work may have more mistakes. The situation says which.',
    'pt-br':
      'Sem ganho claro. A diferença pode ser acaso, ou a economia está comprovada mas algo se perde ou o trabalho pode ter mais erros. A situação diz qual dos casos.',
  },
  'almost-none': {
    en: 'The change is under 1%, too small to matter.',
    'pt-br': 'A mudança é menor que 1%, pequena demais para importar.',
  },
  compared: {
    en: 'The test compares what two programs report. It claims no saving.',
    'pt-br': 'O teste compara o que dois programas relatam. Não afirma economia.',
  },
  'self-check': {
    en: 'The test checks our own measuring with tools whose result is known in advance. It judges no product.',
    'pt-br':
      'O teste confere a nossa própria medição com ferramentas de resultado conhecido. Não julga nenhum produto.',
  },
  'never-used': {
    en: 'The tool was installed and no run used it. The test shows what installing it costs, and nothing about the tool.',
    'pt-br':
      'A ferramenta foi instalada e nenhuma execução a usou. O teste mostra o custo de instalar, e nada sobre a ferramenta.',
  },
  'no-result': {
    en: 'Not tested yet. That is no judgement of the tool.',
    'pt-br': 'Ainda sem teste. Isso não é um julgamento da ferramenta.',
  },
}

const idOf = (answer: Answer, { tone }: Toned): VerdictId => {
  if (tone === 'good') return 'yes'
  if (tone === 'bad') return 'no'
  return isSmall(answer) && !isOpen(answer) ? 'almost-none' : 'unproven'
}

const raceSentence = (language: LanguageId, { id, time, memory, rows }: Race): string => {
  const [fast, small] = [timesOf(language, time.values), timesOf(language, memory.values)]
  const all = int(language, rows.length)
  const same = int(language, rows.filter((row) => row.same).length)
  return language === 'en'
    ? `${TASK[id].en}: vxc is ${fast} as fast as ${RIVAL} and needs ${small} less memory, on average over ${all} repositories. Both report the same in ${same} of them.`
    : `${TASK[id]['pt-br']}: o vxc é ${fast} mais rápido que o ${RIVAL} e usa ${small} menos memória, na média de ${all} repositórios. Os dois relatam o mesmo em ${same} deles.`
}

function ofVxc(test: string): Verdict | undefined {
  const race = races().find(({ id }) => test === `vxc-lint-${id}`)
  if (race)
    return {
      ...(race.time.verdict === 'improves'
        ? { id: 'yes', tone: 'good', with_a_catch: false }
        : { id: 'unproven', tone: 'even' }),
      word: both(
        (language) =>
          `${timesOf(language, race.time.values)} ${language === 'en' ? 'as fast' : 'mais rápido'}`,
      ),
      sentence: both((language) => raceSentence(language, race)),
    }
  const found = findingsAnswer(test)
  return found && { id: 'compared', word: found.word, sentence: found.sentence }
}

const FACTS: Words = { en: 'facts', 'pt-br': 'fatos' }

const NO_ANSWER: Record<'self-check' | 'no-result', Words> = {
  'self-check': { en: 'Check of our own measuring', 'pt-br': 'Conferência da nossa medição' },
  'no-result': { en: 'Not tested yet', 'pt-br': 'Ainda sem teste' },
}

/** What an open result rules out for a typical example, as a sentence of its own. */
const limited = (language: LanguageId, answer: Answer, noun: Words): string | undefined =>
  limitsOf(language, answer).length > 0
    ? `${noun[language]}: ${limitsOf(language, answer).join(', ')}.`
    : undefined

/** What a score answers: nothing about a tool that no run used, and how far a first part is. */
function answerFrom({ answer, task, tested, unused, first }: Brief): Verdict | undefined {
  if (unused)
    return {
      id: 'never-used',
      word: { en: 'No result about the tool', 'pt-br': 'Sem resultado sobre a ferramenta' },
      sentence: unused,
    }
  if (!answer) return undefined
  const kept = task?.kept ?? FACTS
  const toned = toneOf(answer)
  const noun = task && TYPICAL[task.items.en]
  return Object.assign(
    {
      id: idOf(answer, toned),
      tone: toned.tone,
      ...(toned.tone === 'good' && { with_a_catch: toned.catch }),
      situation: situationId(situationOf(answer)),
      ...(tested && { tested: Object.assign({ whole_jobs: !answer.textOnly }, tested) }),
      word: answerWords(answer),
      sentence: both((language) =>
        [
          sentence(sentenceOf(language, answer, kept[language])),
          noun && limited(language, answer, noun),
          first && `${capital((isOpen(answer) ? decisionWords : firstPartWords)(language, first))}.`,
        ]
          .filter(Boolean)
          .join(' '),
      ),
    },
    answer.because && { because: answer.because },
    first && { first_part: first },
  )
}

/** The answer of one test, as its page gives it. */
export function verdictOf(test: string, tool: string): Verdict {
  const own = tool === 'vxc' ? ofVxc(test) : undefined
  if (own) return own
  const id = evalOf(test, tool)?.section === 'instrument' ? 'self-check' : 'no-result'
  const score = id === 'no-result' ? briefScoreOf(test, tool) : undefined
  return (
    (score && answerFrom(score)) ?? {
      id,
      ...(id === 'no-result' && { tone: 'none' }),
      word: NO_ANSWER[id],
      sentence: VERDICTS[id],
    }
  )
}

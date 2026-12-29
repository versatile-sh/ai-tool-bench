import { isSlight } from './duel.ts'
import type { Answer } from './scorecard.ts'
import type { Words } from './status.ts'
import { isStrict, toneOf } from './tone.ts'

/** What really stands behind a result. Two results that a reader has to tell apart never share one. */
export const SITUATIONS = [
  'saves',
  'saves, work open',
  'saves, loses',
  'shorter, whole job open',
  'probably saves',
  'almost no change',
  'no clear difference',
  'too few',
  'first part',
  'probably costs more',
  'costs more',
  'work got worse',
] as const

export type Situation = (typeof SITUATIONS)[number]

/** The name of a situation in the files for programs. */
export const situationId = (situation: Situation): string => situation.replaceAll(/[ ,]+/g, '-')

/** The part of the length of a range that may lie on the other side of zero while a result leans to one side. */
export const LEAN = 0.1

/** Whether nearly the whole range lies on the side to which the change points. */
export const isOneSided = ([low, high]: [number, number], change: number): boolean =>
  Math.max(0, change < 0 ? high : -low) <= LEAN * (high - low)

/**
 * Which way a result leans that is not proven: nearly its whole range lies on one side, and all jobs together,
 * the typical one and most that moved go that way. A saving also needs work that is shown to stay as good.
 */
export function leanOf(answer: Answer): 'less' | 'more' | undefined {
  const { change, proven, spoiled, doubt, early, typical, interval, mostOnly } = answer
  if (proven || spoiled || early || !interval || !typical || isSlight(change)) return undefined
  const less = change < 0
  if (typical < 0 !== less || (mostOnly && (mostOnly.way === 'better') !== less) || (less && doubt))
    return undefined
  return isOneSided(interval, change) ? (less ? 'less' : 'more') : undefined
}

function openOf(answer: Answer): Situation {
  if (answer.early) return 'first part'
  if (answer.few) return 'too few'
  if (isSlight(answer.change)) return 'almost no change'
  const lean = leanOf(answer)
  if (!lean) return 'no clear difference'
  return lean === 'less' ? 'probably saves' : 'probably costs more'
}

/** The one situation of an answer. It changes no colour: that is `toneOf` alone. */
export function situationOf(answer: Answer): Situation {
  const { tone, lossy } = toneOf(answer)
  if (tone === 'bad') return answer.proven && answer.change > 0 ? 'costs more' : 'work got worse'
  if (lossy) return 'saves, loses'
  if (tone !== 'good' && !isStrict(answer)) return openOf(answer)
  if (answer.doubt) return 'saves, work open'
  return answer.textOnly ? 'shorter, whole job open' : 'saves'
}

/** What each situation says, on the page of the method and for programs. */
export const SITUATION_MEANINGS: Record<Situation, Words> = {
  saves: {
    en: 'The saving is proven, and nothing says that the work gets worse.',
    'pt-br': 'A economia está comprovada, e nada diz que o trabalho piora.',
  },
  'saves, work open': {
    en: 'The saving is proven, but the test cannot show that the work stays as good.',
    'pt-br': 'A economia está comprovada, mas o teste não mostra que o trabalho continua tão bom.',
  },
  'saves, loses': {
    en: 'The saving is proven, and more than a little of the text or of the work is lost.',
    'pt-br': 'A economia está comprovada, e se perde mais do que um pouco do texto ou do trabalho.',
  },
  'shorter, whole job open': {
    en: 'The output is proven to be shorter. No AI has done a whole job with it yet, so nothing is said about its price.',
    'pt-br':
      'Está comprovado que a saída é mais curta. Nenhuma IA fez ainda uma tarefa inteira com ela, então nada se diz sobre o preço.',
  },
  'probably saves': {
    en: 'At least nine tenths of the range of a typical example lie on the side of a saving, and the work stayed as good. That is no proof yet: more tests are needed.',
    'pt-br':
      'Pelo menos nove décimos da faixa de um exemplo típico estão do lado da economia, e o trabalho continuou tão bom. Isso ainda não é prova: faltam testes.',
  },
  'almost no change': {
    en: 'The change is under 1%, too small to matter.',
    'pt-br': 'A mudança é menor que 1%, pequena demais para importar.',
  },
  'no clear difference': {
    en: 'It was tested, and the range of a typical example holds both less and more. The difference may be chance. Where an end of the range is within 10% of no change, the page says what is ruled out, such as a large saving.',
    'pt-br':
      'Foi testado, e a faixa de um exemplo típico tem tanto menos como mais. A diferença pode ser acaso. Onde uma ponta da faixa fica a até 10% de nenhuma mudança, a página diz o que está descartado, como uma economia grande.',
  },
  'too few': {
    en: 'It was tested in fewer than 6 independent examples, too few for any word.',
    'pt-br': 'Foi testado em menos de 6 exemplos independentes, poucos para qualquer afirmação.',
  },
  'first part': {
    en: 'The recording goes on, and so far there is no clear difference.',
    'pt-br': 'A gravação continua, e até agora não há diferença clara.',
  },
  'probably costs more': {
    en: 'At least nine tenths of the range of a typical example lie on the side of more. That is no proof yet: more tests are needed.',
    'pt-br':
      'Pelo menos nove décimos da faixa de um exemplo típico estão do lado de mais. Isso ainda não é prova: faltam testes.',
  },
  'costs more': {
    en: 'It is proven that it takes more than the same work without the tool.',
    'pt-br': 'Está comprovado que gasta mais do que o mesmo trabalho sem a ferramenta.',
  },
  'work got worse': {
    en: 'Fewer answers are right, or more than a tenth of the facts is lost.',
    'pt-br': 'Há menos respostas certas, ou mais de um décimo dos fatos se perde.',
  },
}

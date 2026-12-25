import { isSlight } from '../../../src/data/duel.ts'
import { lossOf } from '../../../src/data/loss.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { toneOf, type Tone } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { share } from './words.ts'

/** What a test says before anything else: at most a short sentence, its number or deciding word in a colour. */
export type Headline = { before: string; mark: string; after: string; tone: Tone }

/** What a headline is made of: the same numbers as the badge of the test in the list. */
export type Told = {
  answer?: Answer
  /** The words of a test that answers without a number. */
  word?: Words
  unused?: boolean
  /** The change of a test that is timed and has no price and no length. */
  timed?: { change: number; tone?: Tone }
}

type Said = [before: string, mark: string, after: string]

const SAID = {
  cheaper: { en: ['', '{n}', ' cheaper.'], 'pt-br': ['', '{n}', ' mais barato.'] },
  cheaperCaught: {
    en: ['', '{n}', ' cheaper, with a catch.'],
    'pt-br': ['', '{n}', ' mais barato, com ressalva.'],
  },
  dearer: { en: ['', '{n}', ' more expensive.'], 'pt-br': ['', '{n}', ' mais caro.'] },
  nothing: { en: ['Changes ', 'nothing', '.'], 'pt-br': ['Não muda ', 'nada', '.'] },
  noClearSaving: { en: ['', 'No clear', ' saving.'], 'pt-br': ['', 'Sem', ' economia clara.'] },
  noSaving: { en: ['', 'No', ' saving.'], 'pt-br': ['', 'Não', ' economiza.'] },
  worse: { en: ['The work got ', 'worse', '.'], 'pt-br': ['O trabalho ', 'piorou', '.'] },
  early: { en: ['Too early to ', 'say', '.'], 'pt-br': ['', 'Cedo', ' para dizer.'] },
  shorter: { en: ['', '{n}', ' shorter.'], 'pt-br': ['', '{n}', ' menor.'] },
  shorterCaught: {
    en: ['', '{n}', ' shorter, with a catch.'],
    'pt-br': ['', '{n}', ' menor, com ressalva.'],
  },
  shorterLost: {
    en: ['', '{n}', ' shorter, but it loses things.'],
    'pt-br': ['', '{n}', ' menor, mas perde coisa.'],
  },
  same: { en: ['', 'Same', ' length.'], 'pt-br': ['', 'Mesmo', ' tamanho.'] },
  longer: { en: ['', '{n}', ' longer.'], 'pt-br': ['', '{n}', ' maior.'] },
  longerLost: {
    en: ['', '{n}', ' longer, and loses things.'],
    'pt-br': ['', '{n}', ' maior e perde coisa.'],
  },
  loses: { en: ['', 'Loses', ' things.'], 'pt-br': ['', 'Perde', ' coisa.'] },
  unclearShorter: { en: ['Not clearly ', 'shorter', '.'], 'pt-br': ['Não é claramente ', 'menor', '.'] },
  unclearLonger: { en: ['Not clearly ', 'longer', '.'], 'pt-br': ['Não é claramente ', 'maior', '.'] },
  faster: { en: ['', '{n}', ' faster.'], 'pt-br': ['', '{n}', ' mais rápido.'] },
  slower: { en: ['', '{n}', ' slower.'], 'pt-br': ['', '{n}', ' mais lento.'] },
  sameTime: { en: ['', 'Same', ' time.'], 'pt-br': ['', 'Mesmo', ' tempo.'] },
  unclear: { en: ['', 'No clear', ' difference.'], 'pt-br': ['', 'Sem', ' diferença clara.'] },
  never: { en: ['', 'Never', ' used.'], 'pt-br': ['', 'Nunca', ' usado.'] },
  none: { en: ['', 'No', ' result yet.'], 'pt-br': ['', 'Sem', ' resultado ainda.'] },
} satisfies Record<string, Record<LanguageId, Said>>

type Kind = keyof typeof SAID

const priced = (answer: Answer): Kind => {
  const { change, proven, failed, fewer, lost, doubt, simpler, waiting, spoiled, early } = answer
  const slight = isSlight(change)
  if (proven && !slight && change < 0)
    return failed || fewer || lost || doubt || simpler || waiting || spoiled ? 'cheaperCaught' : 'cheaper'
  if (proven && !slight) return 'dearer'
  if (spoiled) return 'worse'
  if (early) return 'early'
  if (slight) return 'nothing'
  return change < 0 ? 'noClearSaving' : 'noSaving'
}

const loses = ({ lost, loss }: Answer): boolean =>
  lost && (loss === undefined || lossOf(loss).size !== 'none')

const read = (answer: Answer): Kind => {
  const { change, proven, spoiled, lost, doubt, simpler, early } = answer
  const slight = isSlight(change)
  if (proven && !slight && change < 0) {
    if (loses(answer) || spoiled) return 'shorterLost'
    return lost || doubt || simpler ? 'shorterCaught' : 'shorter'
  }
  if (proven && !slight) return loses(answer) || spoiled ? 'longerLost' : 'longer'
  if (spoiled) return 'loses'
  if (early) return 'early'
  if (slight) return 'same'
  return change < 0 ? 'unclearShorter' : 'unclearLonger'
}

const timedKind = ({ change, tone }: NonNullable<Told['timed']>): Kind => {
  if (tone === 'good' || tone === 'bad') return change < 0 ? 'faster' : 'slower'
  return isSlight(change) ? 'sameTime' : 'unclear'
}

function filled(language: LanguageId, kind: Kind, change: number, tone: Tone): Headline {
  const [before, mark, after] = SAID[kind][language]
  return { before, mark: mark.replace('{n}', share(language, change)), after, tone }
}

/** The first word of the words of a test without a number is the one in the colour. */
function said(language: LanguageId, word: Words): Headline {
  const [mark = '', ...rest] = word[language].split(' ')
  return { before: '', mark, after: rest.length > 0 ? ` ${rest.join(' ')}.` : '.', tone: 'good' }
}

/** The headline of a test in one language. */
export function headlineFor(language: LanguageId, { answer, word, unused, timed }: Told): Headline {
  if (unused) return filled(language, 'never', 0, 'none')
  if (word) return said(language, word)
  if (answer)
    return filled(
      language,
      answer.main === 'price' ? priced(answer) : read(answer),
      answer.change,
      toneOf(answer).tone,
    )
  if (timed) return filled(language, timedKind(timed), timed.change, timed.tone ?? 'even')
  return filled(language, 'none', 0, 'none')
}

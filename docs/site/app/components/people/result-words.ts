import type { Words } from '../../../src/data/status.ts'
import { amount, decimal, int, percent } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { Amount, Failure, Finding, Job, Measure, MeasureKind, SideId } from './result.ts'
import { outcomeOf } from './result.ts'

export const SIDE_NAMES: Record<SideId, Words> = {
  alone: { en: 'Claude alone', 'pt-br': 'Só o Claude' },
  sentence: { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
  skill: { en: 'The skill', 'pt-br': 'A skill' },
}

/** The verdict on a side against Claude alone; an open one of a first part is decided later. */
const VERDICTS: Record<Finding, Words> = {
  better: { en: 'It helps', 'pt-br': 'Ajuda' },
  worse: { en: 'Worse', 'pt-br': 'Piora' },
  same: { en: 'Changes nothing', 'pt-br': 'Não muda nada' },
  caught: { en: 'More mistakes', 'pt-br': 'Mais erros' },
  open: { en: 'Not proven', 'pt-br': 'Não comprovado' },
}

const LATER: Words = { en: 'Not decided yet', 'pt-br': 'Ainda sem decisão' }

/** The side that wrote a text, after the word that says so. */
export const WRITTEN: Record<SideId, Words> = {
  alone: { en: 'After, Claude alone', 'pt-br': 'Depois, só o Claude' },
  sentence: { en: 'After, with one plain sentence', 'pt-br': 'Depois, com uma frase simples' },
  skill: { en: 'After, with the skill', 'pt-br': 'Depois, com a skill' },
}

/** The measures that every test of a skill shares, named as the pages of the tools name them. */
export const NAMES: Record<string, Words> = {
  'cost in dollars': { en: 'Price', 'pt-br': 'Preço' },
  'total time in ms': { en: 'Time', 'pt-br': 'Tempo' },
  'thinking tokens': { en: 'Reasoning, in tokens', 'pt-br': 'Raciocínio, em tokens' },
  requests: { en: 'Requests to the AI', 'pt-br': 'Pedidos à IA' },
}

/** The measures on a slider, where a long name has no room. */
export const SHORT_NAMES: Record<string, Words> = {
  'overused words left in percent': { en: 'Overused words', 'pt-br': 'Palavras batidas' },
  'thinking tokens': { en: 'Reasoning', 'pt-br': 'Raciocínio' },
  requests: { en: 'Requests', 'pt-br': 'Pedidos' },
  'right verdicts in percent': { en: 'Programs', 'pt-br': 'Programas' },
  'scripts that tell the change from the repair, in percent': { en: 'Proofs', 'pt-br': 'Provas' },
}

export const verdictOf = (finding: Finding, first: boolean): Words =>
  finding === 'open' && first ? LATER : VERDICTS[finding]

/** One job, several of them, and none, as a sentence needs them. */
type Nouns = { many: Words; one: Words; none: Words }

export const JOBS: Nouns = {
  many: { en: 'jobs', 'pt-br': 'tarefas' },
  one: { en: 'one job', 'pt-br': 'uma tarefa' },
  none: { en: 'none', 'pt-br': 'nenhuma' },
}

export type Tested = {
  /** What the share of the deciding measure is a share of, after the number. */
  share: Words
  /** Said when Claude alone is already nearly perfect, so that a skill has little left to do; `{n}` is its share. */
  room: Words
  /** The same in a few words, beside the verdict; `whole` is for a share of 100. */
  chip: { most: Words; whole?: Words }
  /** What a job is called. */
  jobs: Nouns
  /** What the deciding measure counts, for somebody who meets the word here for the first time. */
  about?: Words
  /** What makes one job right. */
  right?: Words
  names: Record<string, Words>
}

/** The words of each tested skill; one without them uses the words of its plan and the names of its jobs. */
export const TESTED: Record<string, Tested> = {
  unslop: {
    share: { en: 'of the overused words are left', 'pt-br': 'das palavras batidas sobram' },
    room: {
      en: 'Claude alone already takes out {n}% of the overused words. Little is left for a skill to do.',
      'pt-br': 'O Claude sozinho já tira {n}% das palavras batidas. Sobra pouco para uma skill fazer.',
    },
    chip: {
      most: {
        en: 'Claude alone takes out {n}% of the overused words',
        'pt-br': 'O Claude sozinho tira {n}% das palavras batidas',
      },
    },
    jobs: {
      many: { en: 'texts', 'pt-br': 'textos' },
      one: { en: 'one text', 'pt-br': 'um texto' },
      none: { en: 'none', 'pt-br': 'nenhum' },
    },
    about: {
      en: 'Words that AIs use far too often, such as delve or showcasing. Fewer is better.',
      'pt-br': 'Palavras que as IAs usam demais em inglês, como delve ou showcasing. Menos é melhor.',
    },
    right: {
      en: 'Every fact is there and nothing was made up.',
      'pt-br': 'Todos os fatos estão lá e nada foi inventado.',
    },
    names: {
      'bird-count': { en: 'A bird club counts in winter', 'pt-br': 'Um clube conta pássaros no inverno' },
      'dryer-repair': { en: 'A reply to an angry customer', 'pt-br': 'Resposta a um cliente irritado' },
      'ferry-timetable': {
        en: 'The winter times of a ferry',
        'pt-br': 'Os horários de inverno de uma balsa',
      },
      'power-cut': { en: 'A report on a power cut', 'pt-br': 'Relatório de uma falta de luz' },
      'repair-cafe': { en: 'A guide for new volunteers', 'pt-br': 'Um guia para novos voluntários' },
      'rowing-club': { en: 'A letter to a rowing club', 'pt-br': 'Uma carta para o clube de remo' },
      'rye-bread': { en: "An aunt's recipe for rye bread", 'pt-br': 'A receita de pão de centeio da tia' },
      'school-garden': { en: 'A report on a school garden', 'pt-br': 'Relatório de uma horta escolar' },
      'tide-package': { en: 'The notes of a program on tides', 'pt-br': 'As notas de um programa de marés' },
      'tool-release': { en: 'What is new in a program', 'pt-br': 'As novidades de um programa' },
      'tower-clock': { en: 'The label of an old tower clock', 'pt-br': 'A placa de um relógio de torre' },
      'walking-trail': { en: 'The website of a walking trail', 'pt-br': 'O site de uma trilha' },
    },
  },
  'blast-radius': {
    share: { en: 'of the programs are judged right', 'pt-br': 'dos programas são julgados certo' },
    room: {
      en: 'Claude alone already judges {n}% of the programs right. Little is left for a skill to find.',
      'pt-br': 'O Claude sozinho já julga certo {n}% dos programas. Sobra pouco para uma skill achar.',
    },
    chip: {
      most: { en: 'Claude alone finds {n}%', 'pt-br': 'O Claude sozinho acha {n}%' },
      whole: { en: 'Claude alone found everything', 'pt-br': 'O Claude sozinho achou tudo' },
    },
    jobs: JOBS,
    about: {
      en: 'Each job is a change to a library and a list of programs that use it. Which ones break? More right answers are better.',
      'pt-br':
        'Cada tarefa é uma mudança numa biblioteca e uma lista de programas que usam ela. Quais quebram? Mais respostas certas é melhor.',
    },
    right: {
      en: 'Every program is judged right, and a script proves every break.',
      'pt-br': 'Todos os programas foram julgados certo, e um script prova cada quebra.',
    },
    names: {
      'decimal-fewer-copies': {
        en: 'Exact numbers, copied less',
        'pt-br': 'Números exatos, com menos cópias',
      },
      'earcut-no-garbage': { en: 'Cutting areas into triangles', 'pt-br': 'Cortar áreas em triângulos' },
      'envconfig-once': {
        en: 'Reading the settings of a program',
        'pt-br': 'Ler as configurações de um programa',
      },
      'flatted-smaller-files': { en: 'A shorter file format', 'pt-br': 'Um formato de arquivo mais curto' },
      'httprouter-less-garbage': {
        en: 'Finding the page for an address',
        'pt-br': 'Achar a página de um endereço',
      },
      'jwt-cheap-refusals': {
        en: 'Refusing old logins sooner',
        'pt-br': 'Recusar logins vencidos mais cedo',
      },
      'kdbush-lazy': { en: 'Finding points on a map', 'pt-br': 'Achar pontos num mapa' },
      'lumberjack-buffer': { en: 'Writing log files in blocks', 'pt-br': 'Gravar logs em blocos' },
      'nanoevents-cleanup': {
        en: 'Tidying up an event library',
        'pt-br': 'Arrumar uma biblioteca de eventos',
      },
      'pbf-fewer-bytes': {
        en: 'A compact format in fewer bytes',
        'pt-br': 'Um formato compacto com menos bytes',
      },
      'scs-improvements': {
        en: 'Five changes to web sessions',
        'pt-br': 'Cinco mudanças nas sessões de sites',
      },
      'set-cookie-less-work': {
        en: 'Reading cookies with less work',
        'pt-br': 'Ler cookies com menos trabalho',
      },
    },
  },
}

type Lost = { one: Words; many: Words; short: Words }

/** The checks of a judge in the words of a reader: what went wrong when one failed, of one job and of many. */
export const LOST: Record<string, Lost> = {
  'every fact is kept': {
    one: { en: 'lost a fact', 'pt-br': 'perdeu um fato' },
    many: { en: 'lost a fact', 'pt-br': 'perderam um fato' },
    short: { en: 'A fact got lost', 'pt-br': 'Um fato se perdeu' },
  },
  'nothing is added': {
    one: { en: 'made something up', 'pt-br': 'inventou algo' },
    many: { en: 'made something up', 'pt-br': 'inventaram algo' },
    short: { en: 'Something was made up', 'pt-br': 'Algo foi inventado' },
  },
  'half of the tells are gone': {
    one: { en: 'kept most of the overused words', 'pt-br': 'ficou com a maioria das palavras batidas' },
    many: { en: 'kept most of the overused words', 'pt-br': 'ficaram com a maioria das palavras batidas' },
    short: { en: 'Most of the overused words stayed', 'pt-br': 'A maioria das palavras batidas ficou' },
  },
  'every verdict is right': {
    one: { en: 'judged a program wrong', 'pt-br': 'julgou um programa errado' },
    many: { en: 'judged a program wrong', 'pt-br': 'julgaram um programa errado' },
    short: { en: 'A program was judged wrong', 'pt-br': 'Um programa foi julgado errado' },
  },
  'every broken place has a proof': {
    one: { en: 'left a break without proof', 'pt-br': 'deixou uma quebra sem prova' },
    many: { en: 'left a break without proof', 'pt-br': 'deixaram uma quebra sem prova' },
    short: { en: 'A break has no proof', 'pt-br': 'Uma quebra ficou sem prova' },
  },
}

const WRONG: Lost = {
  one: { en: 'went wrong', 'pt-br': 'deu errado' },
  many: { en: 'went wrong', 'pt-br': 'deram errado' },
  short: { en: 'It went wrong', 'pt-br': 'Deu errado' },
}

export const lostOf = (check: string): Lost => LOST[check] ?? WRONG

/** What went wrong in one job: in the only try, or in so many of them. */
export function shortOf(language: LanguageId, { check, skill, of }: Failure): string {
  const short = lostOf(check).short[language]
  if (of === 1) return `${short}.`
  return language === 'en' ? `${short} in ${skill} of ${of} tries.` : `${short} em ${skill} de ${of} vezes.`
}

const OUTCOMES: Record<'better' | 'worse', Record<'plain' | 'slight', Words>> = {
  better: {
    plain: { en: 'Better', 'pt-br': 'Melhor' },
    slight: { en: 'A bit better', 'pt-br': 'Pouco melhor' },
  },
  worse: {
    plain: { en: 'Worse', 'pt-br': 'Pior' },
    slight: { en: 'A bit worse', 'pt-br': 'Pouco pior' },
  },
}

/** What the skill made of one job, as one badge: a mistake first, and yellow for what is less than one thing. */
export function badgeOf(job: Job, better: Measure['better']): { tone: Tone; words: Words } {
  const [failure] = job.failures
  if (failure) return { tone: 'bad', words: lostOf(failure.check).short }
  const { is, slight } = outcomeOf(job, better)
  if (is === 'same') return { tone: 'even', words: { en: 'The same', 'pt-br': 'Igual' } }
  if (slight) return { tone: 'even', words: OUTCOMES[is].slight }
  return { tone: is === 'better' ? 'good' : 'bad', words: OUTCOMES[is].plain }
}

export const jobName = (skill: string, job: string): Words => {
  const name = job.replaceAll('-', ' ')
  return TESTED[skill]?.names[job] ?? { en: name, 'pt-br': name }
}

/** A share with one digit. Only everything is called 100, and only nothing is called 0. */
function shareOf(language: LanguageId, value: number): string {
  if (value === 0 || value === 100) return int(language, value)
  return decimal(language, Math.min(99.9, Math.max(0.1, value)), 1)
}

/** One value of a measure as a table says it. */
export function valueOf(language: LanguageId, kind: MeasureKind, value: number): string {
  if (kind === 'share') return `${shareOf(language, value)}%`
  if (kind === 'price')
    return (language === 'en' ? '$' : 'US$ ') + decimal(language, value, value < 1 ? 3 : 2)
  if (kind === 'time') return amount(language, 'ms', value)
  return kind === 'count' ? decimal(language, value, 1) : int(language, value)
}

/** A difference as a sentence says it: in points for a share, in percent for everything else, or none. */
export function changeWords(language: LanguageId, kind: MeasureKind, change: number): string {
  const english = language === 'en'
  if (Math.abs(change) < 0.05) return english ? 'the same' : 'igual'
  const size = Math.abs(change)
  const points = english ? 'points' : 'pontos'
  const much =
    kind === 'share' ? `${decimal(language, size, 1)} ${points}` : percent(language, size).replace('+', '')
  if (change > 0) return `${much} ${english ? 'more' : 'a mais'}`
  return `${much} ${english ? 'less' : 'a menos'}`
}

/** So many of so many; an average of several texts keeps one digit. */
export function countWords(language: LanguageId, { right, of }: Amount): string {
  const number = (value: number) =>
    Number.isInteger(value) ? int(language, value) : decimal(language, value, 1)
  return `${number(right)} ${language === 'en' ? 'of' : 'de'} ${number(of)}`
}

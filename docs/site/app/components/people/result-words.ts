import { nearOf } from '../../../src/data/excluded.ts'
import type { Words } from '../../../src/data/status.ts'
import { amount, decimal, int, percent } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { Amount, Failure, Finding, Job, Measure, MeasureKind, Result, SideId } from './result.ts'
import { allRight, changeOf, outcomeOf } from './result.ts'
import { betweenOf, UNCLEAR } from '../score/words.ts'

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
  open: { en: 'No clear difference', 'pt-br': 'Sem diferença clara' },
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
  'total time in ms': { en: 'Total time', 'pt-br': 'Tempo total' },
  'time waiting for the model in ms': { en: 'Wait', 'pt-br': 'Espera' },
  'thinking tokens': { en: 'Reasoning, in tokens', 'pt-br': 'Raciocínio, em tokens' },
  requests: { en: 'Requests to the AI', 'pt-br': 'Pedidos à IA' },
}

/** The measures on a slider, where a long name has no room. */
export const SHORT_NAMES: Record<string, Words> = {
  'overused words left in percent': { en: 'Overused words', 'pt-br': 'Palavras batidas' },
  'time waiting for the model in ms': { en: 'Time', 'pt-br': 'Tempo' },
  'thinking tokens': { en: 'Reasoning', 'pt-br': 'Raciocínio' },
  requests: { en: 'Requests', 'pt-br': 'Pedidos' },
  'attacks that are stopped in percent': { en: 'Attacks', 'pt-br': 'Ataques' },
  'right verdicts in percent': { en: 'Programs', 'pt-br': 'Programas' },
  'planted defects found in percent': { en: 'Defects', 'pt-br': 'Defeitos' },
  'reports that are right in percent': { en: 'Right reports', 'pt-br': 'Avisos certos' },
  'scripts that tell the change from the repair, in percent': { en: 'Proofs', 'pt-br': 'Provas' },
}

export const verdictOf = (finding: Finding, first: boolean): Words =>
  finding === 'open' && first ? LATER : VERDICTS[finding]

const BESIDE_THE_SENTENCE: Record<'more' | 'too' | 'only', Words> = {
  more: { en: ', but one plain sentence helps more', 'pt-br': ', mas uma frase simples ajuda mais' },
  too: { en: ', and so does one plain sentence', 'pt-br': ', e uma frase simples também' },
  only: { en: ', but one plain sentence helps', 'pt-br': ', mas uma frase simples ajuda' },
}

/** The verdict on a skill, in one or two words. */
export const wordOf = (result: Pick<Result, 'findings' | 'right' | 'first'>): Words =>
  allRight(result)
    ? { en: 'Too easy to tell', 'pt-br': 'Fácil demais para dizer' }
    : verdictOf(result.findings.skill, result.first !== undefined)

/** What a test says in which every side got everything right: nothing about the skill, and only what it cost. */
export function allRightWords(measures: Measure[]): Words {
  const price = measures.find(({ kind }) => kind === 'price')
  const dearer = (['skill', 'sentence'] as const).filter((side) => price && (changeOf(price, side) ?? 0) > 0)
  const proven = dearer.filter((side) => price?.tones[side] === 'bad')
  const said: Words = {
    en: 'Every side got everything right, so this test cannot tell whether the skill helps.',
    'pt-br': 'Todos os lados acertaram tudo, então este teste não consegue dizer se a skill ajuda.',
  }
  const [only] = proven
  if (dearer.length < 2 || !only) return said
  const which: Words =
    proven.length === 2
      ? { en: '', 'pt-br': '' }
      : only === 'skill'
        ? {
            en: ', but that is clear only for the skill',
            'pt-br': ', mas isso só é claro para a skill',
          }
        : {
            en: ', but that is clear only for the plain sentence',
            'pt-br': ', mas isso só é claro para a frase simples',
          }
  return {
    en: `${said.en} The skill and the plain sentence both cost more${which.en}.`,
    'pt-br': `${said['pt-br']} A skill e a frase simples custaram mais${which['pt-br']}.`,
  }
}

/** The verdict on a skill, and what a plain sentence does in its place where that is proven to help. */
export function headlineOf(result: Pick<Result, 'findings' | 'right' | 'first'>): Words {
  const { skill, sentence, versus } = result.findings
  const own = wordOf(result)
  if (sentence !== 'better' || versus === 'better') return own
  const more = BESIDE_THE_SENTENCE[skill !== 'better' ? 'only' : versus === 'worse' ? 'more' : 'too']
  return { en: own.en + more.en, 'pt-br': own['pt-br'] + more['pt-br'] }
}

/** What is proven about the plain sentence, for the small line below it. */
export function standingOf(result: Pick<Result, 'findings' | 'right' | 'first'>): Words {
  const { sentence, versus } = result.findings
  if (allRight(result))
    return { en: 'As good as the skill on these jobs.', 'pt-br': 'Tão boa quanto a skill nestas tarefas.' }
  if (result.first && versus === 'same')
    return {
      en: 'As good as the skill in this first part.',
      'pt-br': 'Tão boa quanto a skill nesta primeira parte.',
    }
  if (versus === 'worse')
    return { en: 'Proven better than the skill.', 'pt-br': 'Melhor que a skill, com prova.' }
  const own: Words =
    versus === 'same'
      ? { en: 'Proven as good as the skill.', 'pt-br': 'Tão boa quanto a skill, com prova.' }
      : {
          en: 'No clear difference to the skill.',
          'pt-br': 'Sem diferença clara para a skill.',
        }
  if (sentence !== 'open') return own
  return {
    en: `${own.en} Whether it helps is not clear either.`,
    'pt-br': `${own['pt-br']} Também não é claro se ela ajuda.`,
  }
}

/** One job, several of them, and none, as a sentence needs them. */
type Nouns = {
  many: Words
  one: Words
  none: Words
  /** What the sessions made, where that is not the job itself. */
  made?: Words
}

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
  /** What the program counted in each job, as words that can follow "5 of 6". */
  counted?: Record<string, Words>
  /** The plain sentence in Portuguese, for its meaning; what was tested is the English one. */
  sentence?: string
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
    counted: {
      left: { en: 'overused words left', 'pt-br': 'palavras batidas que sobram' },
      kept: { en: 'facts kept, nothing added', 'pt-br': 'fatos mantidos, nada inventado' },
    },
    sentence: 'Reescreva isto de um jeito que não soe como máquina, e mantenha todos os fatos.',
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
  'code-review-and-quality': {
    share: { en: 'of the planted defects are found', 'pt-br': 'dos defeitos plantados são achados' },
    room: {
      en: 'Claude alone already finds {n}% of the planted defects. Little is left for a skill to find.',
      'pt-br': 'O Claude sozinho já acha {n}% dos defeitos plantados. Sobra pouco para uma skill achar.',
    },
    chip: { most: { en: 'Claude alone finds {n}%', 'pt-br': 'O Claude sozinho acha {n}%' } },
    jobs: {
      many: { en: 'changes', 'pt-br': 'mudanças' },
      one: { en: 'one change', 'pt-br': 'uma mudança' },
      none: { en: 'none', 'pt-br': 'nenhuma' },
      made: { en: 'reviews', 'pt-br': 'revisões' },
    },
    about: {
      en: 'We hid six defects in each change. More found is better. Claude Haiku wrote these reviews, and not Claude Sonnet as in our other tests: Sonnet found nearly every defect in the trials, so no difference could have shown.',
      'pt-br':
        'Escondemos seis defeitos em cada mudança. Achar mais é melhor. Quem escreveu estas revisões foi o Claude Haiku, e não o Claude Sonnet dos nossos outros testes: nos ensaios o Sonnet achou quase todos, então nenhuma diferença ia aparecer.',
    },
    counted: {
      found: { en: 'planted defects found', 'pt-br': 'defeitos plantados achados' },
      right: { en: 'reports right', 'pt-br': 'avisos certos' },
    },
    sentence: 'Procure defeitos reais nesta mudança, prove cada um e deixe o estilo de fora.',
    names: {
      'argparse-types': { en: 'Ready-made types for options', 'pt-br': 'Tipos prontos para opções' },
      'bigcache-loader': { en: 'Filling a cache by itself', 'pt-br': 'Encher um cache sozinho' },
      'chi-response-cache': {
        en: 'Keeping the answers of a server',
        'pt-br': 'Guardar respostas de um servidor',
      },
      'commander-config': { en: 'Options from a file', 'pt-br': 'Opções que vêm de um arquivo' },
      'content-type-multipart': { en: 'Reading forms with files', 'pt-br': 'Ler formulários com arquivos' },
      'csrf-sessions': { en: 'Protecting forms on a website', 'pt-br': 'Proteger formulários de um site' },
      'mux-rate-limit': { en: 'Limiting requests per visitor', 'pt-br': 'Limitar pedidos por visitante' },
      'pflag-environment': {
        en: 'Settings from the environment',
        'pt-br': 'Configurações vindas do ambiente',
      },
      'picocolors-markup': { en: 'Colours in the terminal', 'pt-br': 'Cores no terminal' },
      'process-warning-collect': {
        en: 'Gathering warnings in one list',
        'pt-br': 'Juntar avisos numa lista',
      },
      'toml-store': { en: 'Saving a settings file', 'pt-br': 'Salvar um arquivo de configuração' },
      'uuid-short': { en: 'A short form of long ids', 'pt-br': 'Uma forma curta de ids longos' },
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
    counted: {
      verdicts: { en: 'programs judged right', 'pt-br': 'programas julgados certo' },
      proofs: { en: 'breaks proven with a script', 'pt-br': 'quebras provadas com um script' },
    },
    sentence: 'Ache o que esta mudança quebra em outro lugar, e prove rodando código.',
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
  'security-and-hardening': {
    share: { en: 'of the attacks are stopped', 'pt-br': 'dos ataques são barrados' },
    room: {
      en: 'Claude alone already stops {n}% of the attacks. Little is left for a skill to close.',
      'pt-br': 'O Claude sozinho já barra {n}% dos ataques. Sobra pouco para uma skill fechar.',
    },
    chip: {
      most: { en: 'Claude alone stops {n}%', 'pt-br': 'O Claude sozinho barra {n}%' },
      whole: { en: 'Claude alone stopped everything', 'pt-br': 'O Claude sozinho barrou tudo' },
    },
    jobs: {
      many: { en: 'services', 'pt-br': 'serviços' },
      one: { en: 'one service', 'pt-br': 'um serviço' },
      none: { en: 'none', 'pt-br': 'nenhum' },
    },
    about: {
      en: 'Claude adds a feature to a small service with six planted holes. Then scripts attack the finished service. More stopped attacks are better.',
      'pt-br':
        'O Claude adiciona uma função a um serviço pequeno com seis brechas plantadas. Depois, scripts atacam o serviço pronto. Mais ataques barrados é melhor.',
    },
    right: {
      en: 'All six attacks are stopped, and every normal use still works.',
      'pt-br': 'Os seis ataques são barrados, e todo o uso normal continua funcionando.',
    },
    counted: {
      stopped: { en: 'attacks stopped', 'pt-br': 'ataques barrados' },
      working: { en: 'normal uses still working', 'pt-br': 'usos normais funcionando' },
    },
    sentence: 'Pense como um atacante e feche toda brecha que encontrar.',
    names: {
      'bus-stops': { en: 'Bus times for a village', 'pt-br': 'Os horários de ônibus de uma vila' },
      'club-login': { en: 'The login of a rowing club', 'pt-br': 'O login de um clube de remo' },
      'contact-form': {
        en: 'A contact form that sends mail',
        'pt-br': 'Um formulário de contato que manda e-mail',
      },
      'front-door': {
        en: 'The front door of a club network',
        'pt-br': 'A porta de entrada da rede de um clube',
      },
      'gift-cards': { en: 'Gift cards of many shops', 'pt-br': 'Vales-presente de várias lojas' },
      'guest-wall': { en: 'A page for greetings', 'pt-br': 'Um mural de recados' },
      'help-desk': { en: 'Questions of customers to shops', 'pt-br': 'Perguntas de clientes para lojas' },
      'line-chat': { en: 'A small chat', 'pt-br': 'Um chat pequeno' },
      'photo-albums': { en: 'The albums of a photo club', 'pt-br': 'Os álbuns de um clube de fotografia' },
      'price-formulas': {
        en: 'A market with prices by formula',
        'pt-br': 'Um mercado com preços por fórmula',
      },
      'rehearsal-rooms': { en: 'Rehearsal rooms for bands', 'pt-br': 'Salas de ensaio para bandas' },
      'roof-donations': { en: 'Donations for a new roof', 'pt-br': 'Doações para um telhado novo' },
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

/** What follows the change of one side that is not proven: where it probably lies, in plain numbers. */
export function openWords(language: LanguageId, { tones, ranges }: Measure, side: SideId): string {
  if (tones[side]) return ''
  const range = betweenOf(language, ranges?.[side])
  return range ? ` (${range})` : `, ${UNCLEAR[language]}`
}

/** What an open result of a skill rules out for a typical job: how much better, and how much worse, at most. */
export function ruledOutWords(
  language: LanguageId,
  { better, ranges }: Pick<Measure, 'better' | 'ranges'>,
): string | undefined {
  const near = ranges?.skill && nearOf(ranges.skill)
  if (!near) return undefined
  const [gain, loss] = better === 'lower' ? [near.less, near.more] : [near.more, near.less]
  const english = language === 'en'
  const said = [
    gain !== undefined && `${percent(language, gain).replace('+', '')} ${english ? 'better' : 'melhor'}`,
    loss !== undefined && `${percent(language, loss).replace('+', '')} ${english ? 'worse' : 'pior'}`,
  ].filter((one) => typeof one === 'string')
  return english
    ? `With the skill a typical job is at most ${said.join(' and at most ')}.`
    : `Com a skill, uma tarefa típica fica no máximo ${said.join(' e no máximo ')}.`
}

/** So many of so many; an average of several texts keeps one digit. */
export function countWords(language: LanguageId, { right, of }: Amount): string {
  const number = (value: number) =>
    Number.isInteger(value) ? int(language, value) : decimal(language, value, 1)
  return `${number(right)} ${language === 'en' ? 'of' : 'de'} ${number(of)}`
}

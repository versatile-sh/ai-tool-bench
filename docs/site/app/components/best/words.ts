import type { Ceiling } from '../../../src/data/ceilings.ts'
import { COST, type Known, type Named, type Waits } from '../../../src/data/choices.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { recordedWords, type FirstPart } from '../../../src/data/first-part.ts'
import type { Words } from '../../../src/data/status.ts'
import { WITH_CATCH } from '../../../src/data/tone.ts'
import { decimal, int } from '../../../src/format.ts'
import { KINDS } from '../../../src/i18n/asked.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { LABELS, lossWords, share } from '../score/words.ts'

export const JOB_KINDS = {
  plain: { en: 'Without installing anything', 'pt-br': 'Sem instalar nada' },
  commands: { en: 'What commands print', 'pt-br': 'O que os comandos imprimem' },
  code: { en: 'Files of code', 'pt-br': 'Arquivos de código' },
  web: { en: 'Web pages', 'pt-br': 'Páginas web' },
  data: { en: 'Data', 'pt-br': 'Dados' },
  other: { en: 'Other jobs', 'pt-br': 'Outras tarefas' },
} satisfies Record<string, Words>

export type JobKind = keyof typeof JOB_KINDS

/** A job by its name in the case files: its words, its kind and the command that people know it by. */
type JobWords = { name: Words; kind: JobKind; typed?: string }

const job = (kind: JobKind, en: string, pt: string, typed?: string): JobWords => ({
  name: { en, 'pt-br': pt },
  kind,
  typed,
})

export const JOB_WORDS: Record<string, JobWords> = {
  'search in files': job('commands', 'Search in files', 'Procurar em arquivos', 'grep'),
  'list a folder': job('commands', 'List a folder', 'Listar uma pasta', 'ls'),
  'find files': job('commands', 'Find files', 'Achar arquivos', 'find'),
  'count lines': job('commands', 'Count lines', 'Contar linhas', 'wc -l'),
  'compare two files': job('commands', 'Compare two files', 'Comparar dois arquivos', 'diff'),
  'see what changed': job(
    'commands',
    'See what changed in a project',
    'Ver o que mudou num projeto',
    'git diff',
  ),
  'read the history of a project': job(
    'commands',
    'Read the history of a project',
    'Ler o histórico de um projeto',
    'git log',
  ),
  'see one commit': job('commands', 'See one commit', 'Ver um commit', 'git show'),
  'see which files are changed': job(
    'commands',
    'See which files are changed',
    'Ver quais arquivos mudaram',
    'git status',
  ),
  'read a source file': job('code', 'Read a source file', 'Ler um arquivo de código', 'cat'),
  'read a JavaScript file': job('code', 'Read a JavaScript file', 'Ler um arquivo JavaScript'),
  'see what a Python file holds': job(
    'code',
    'See what a Python file holds',
    'Ver o que um arquivo Python tem',
  ),
  'see what changed in a file': job('code', 'See what changed in a file', 'Ver o que mudou num arquivo'),
  'read a whole folder': job('code', 'Read a whole folder of code', 'Ler uma pasta inteira de código'),
  'make the same change in many places': job(
    'code',
    'Make the same change in many places',
    'Fazer a mesma mudança em muitos lugares',
  ),
  'ask how a code base hangs together': job(
    'code',
    'Ask how a code base hangs together',
    'Perguntar como as partes de um código se ligam',
  ),
  'find who calls a function': job('code', 'Find who calls a function', 'Achar quem chama uma função'),
  'read a web page': job('web', 'Read a web page', 'Ler uma página web'),
  'read a JSON file': job('data', 'Read a JSON file', 'Ler um arquivo JSON'),
  'read a log': job('data', 'Read a log', 'Ler um log'),
}

const NO_TAGS: Words = { en: 'Text without tags', 'pt-br': 'Texto sem tags' }

/** The ways without a tool whose names hold more than a command; every other one is the same in both languages. */
export const PLAIN_WORDS: Record<string, Words> = {
  'a request that ends with +holes, and a hook that adds three sentences': {
    en: 'a request that ends with +holes, and a hook that adds three sentences',
    'pt-br': 'um pedido que termina com +holes, e um hook que acrescenta três frases',
  },
  'wc -l < file': { en: 'wc -l < file', 'pt-br': 'wc -l < arquivo' },
  'ls -R in the folder': { en: 'ls -R in the folder', 'pt-br': 'ls -R na pasta' },
  'HTML without its tags, by one line of Perl': NO_TAGS,
  'claude without four tools, its own skills by name only': {
    en: 'claude without four tools, its own skills by name only',
    'pt-br': 'claude sem quatro ferramentas, com as próprias skills só pelo nome',
  },
}

/** Whether a way without a tool has a name in words, and is nothing that one types. */
export const isSpoken = ({ en }: Words): boolean => en === NO_TAGS.en

/** How the agent came to the text in a recording, where its saving holds for that way only. */
export const HOW_WORDS: Record<string, Words> = {
  'work-html-to-markdown': { en: 'with the page pasted in', 'pt-br': 'com a página colada' },
}

/** The named things that a single text loses, each with its count. */
export function lostParts(language: LanguageId, parts: Named['parts']): string {
  const [of, and] = language === 'en' ? ['of', 'and'] : ['de', 'e']
  const said = parts.map(({ kind, lost, of: all }) => {
    const name = KINDS[kind]?.[language][all === 1 ? 0 : 1] ?? kind
    return `${int(language, lost)} ${of} ${int(language, all)} ${name}`
  })
  const last = said.pop() ?? ''
  return said.length > 0 ? `${said.join(', ')} ${and} ${last}` : last
}

/** Lost things by a shorter name than KINDS gives them, for a badge. */
const BRIEFLY: Record<string, Words> = { 'link addresses': { en: 'links', 'pt-br': 'links' } }

/** What a way loses, in one badge: the first of its named things, and whether there are more. */
export function lossBadge(language: LanguageId, [first, ...more]: Named['parts']): string {
  if (!first) return WITH_CATCH[language]
  const lost = [int(language, first.lost), int(language, first.of)]
  const name = BRIEFLY[first.kind]?.[language] ?? KINDS[first.kind]?.[language][1] ?? first.kind
  return language === 'en'
    ? `loses ${lost.join(' of ')} ${name}${more.length > 0 ? ' and more' : ''}`
    : `perde ${lost.join(' de ')} ${name}${more.length > 0 ? ' e mais' : ''}`
}

/** The jobs of a recording in which it was counted how much they can save, as the name of a row. */
export const RECORDING_WORDS: Record<string, Words> = {
  'agent-sessions': { en: 'Usual jobs', 'pt-br': 'Tarefas comuns' },
  'agent-rewrite-codemod': {
    en: 'Made for one change in many places',
    'pt-br': 'Feitas para uma mudança em muitos lugares',
  },
  'agent-rewrite-comby': {
    en: 'Made for one change in many places',
    'pt-br': 'Feitas para uma mudança em muitos lugares',
  },
  'work-ast-grep-repo': { en: 'Made for finding definitions', 'pt-br': 'Feitas para achar definições' },
  'work-difftastic-repo': { en: 'Made for git diff', 'pt-br': 'Feitas para git diff' },
  'work-esbuild-repo': { en: 'Made for reading JavaScript', 'pt-br': 'Feitas para ler JavaScript' },
  'work-yek-repo': {
    en: 'Made for questions about a folder',
    'pt-br': 'Feitas para perguntas sobre uma pasta',
  },
}

/** The kinds of example inside a test, by their names there, as they stand inside a sentence. */
export const PART_WORDS: Record<string, Words> = {
  'rewrite-few': { en: 'a change in 6 to 13 places', 'pt-br': 'uma mudança em 6 a 13 lugares' },
  'rewrite-some': { en: 'a change in 46 to 181 places', 'pt-br': 'uma mudança em 46 a 181 lugares' },
  'rewrite-many': { en: 'a change in 307 to 1,607 places', 'pt-br': 'uma mudança em 307 a 1.607 lugares' },
  'small: flask': { en: 'a small repository (Flask)', 'pt-br': 'um repositório pequeno (Flask)' },
  'medium: django': { en: 'a medium repository (Django)', 'pt-br': 'um repositório médio (Django)' },
  'large: kubernetes': {
    en: 'a large repository (Kubernetes)',
    'pt-br': 'um repositório grande (Kubernetes)',
  },
  'what breaks when it changes': { en: 'what breaks when it changes', 'pt-br': 'o que quebra quando muda' },
  'who calls it': { en: 'who calls it', 'pt-br': 'quem chama' },
  'how one function reaches another': {
    en: 'how one function reaches another',
    'pt-br': 'como uma função chega a outra',
  },
}

/** What a tool costs beside the numbers of a test, by the words of its case file. */
export const COST_WORDS: Record<string, Words> = {
  'the time to build the map': { en: 'the time to build the map', 'pt-br': 'o tempo para montar o mapa' },
  'the time to build the index': {
    en: 'the time to build the index',
    'pt-br': 'o tempo para montar o índice',
  },
  'the time of its hooks in the last session, where it fills its store': {
    en: 'the time it takes in the last session to keep what happens',
    'pt-br': 'o tempo que ele leva na última sessão para guardar o que acontece',
  },
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** Words as they go on inside a sentence; a word in capitals, such as JSON, stays. */
export const small = (text: string): string =>
  /^\p{Lu}\P{Lu}/u.test(text) ? text.charAt(0).toLowerCase() + text.slice(1) : text

/** The words of a job; one without words of its own keeps the name from the case file. */
export const jobWords = (id: string): JobWords => JOB_WORDS[id] ?? job('other', capital(id), capital(id))

/** The jobs whose own name has more than four words, as a list calls them. */
const LISTED: Record<string, Words> = {
  'read a JSON file, pasted': { en: 'Pasted JSON', 'pt-br': 'JSON colado' },
  'read a log, pasted': { en: 'Pasted log', 'pt-br': 'Log colado' },
  'see what changed': { en: 'See what changed', 'pt-br': 'Ver o que mudou' },
  'read the history of a project': { en: 'Read the history', 'pt-br': 'Ler o histórico' },
  'see which files are changed': { en: 'See changed files', 'pt-br': 'Ver arquivos mudados' },
  'read a source file': { en: 'Read a source file', 'pt-br': 'Ler código-fonte' },
  'see what a Python file holds': { en: 'Outline a Python file', 'pt-br': 'Estrutura de arquivo Python' },
  'see what changed in a file': { en: 'Changes in one file', 'pt-br': 'Mudanças num arquivo' },
  'read a whole folder': { en: 'Read a whole folder', 'pt-br': 'Ler uma pasta inteira' },
  'make the same change in many places': {
    en: 'Change in many places',
    'pt-br': 'Mudança em muitos lugares',
  },
  'find who calls a function': { en: 'Who calls a function', 'pt-br': 'Quem chama uma função' },
  'ask how a code base hangs together': {
    en: 'Questions about large code',
    'pt-br': 'Perguntas sobre código grande',
  },
}

/** What to use for a job for which no tool is proven, and what is known about it. */
export const NO_TOOL: Words = { en: 'Nothing installed', 'pt-br': 'Sem instalar nada' }
export const NONE_BETTER: Words = {
  en: 'no tested tool clearly saves',
  'pt-br': 'nenhuma testada economiza com clareza',
}

/** The name of a job where it has one line; its own name stands behind a click. */
export const listedJob = (id: string): Words => LISTED[id] ?? jobWords(id).name

export const KNOWN: Record<Known | 'not-tested', Words> = {
  proven: { en: 'Proven', 'pt-br': 'Comprovado' },
  'named-loss': { en: 'Only if you accept a loss', 'pt-br': 'Só se você aceitar uma perda' },
  'none-proven': { en: 'No clear saving yet', 'pt-br': 'Ainda sem economia clara' },
  'saves-with-loss': { en: 'Saves only with a loss', 'pt-br': 'Só economiza com perda' },
  'nothing-saves': { en: 'No tested tool saves here', 'pt-br': 'Nenhuma testada economiza aqui' },
  'not-tested': { en: 'Not tested yet', 'pt-br': 'Ainda não testado' },
}

/** What is known about a job; where the closest way was never in a whole job, that and not a word more. */
export const knownWords = (known: Known, closest?: { choice: { reason: string } }): Words =>
  known === 'none-proven' && closest?.choice.reason === 'candidate'
    ? LABELS['shorter, whole job open']
    : KNOWN[known]

/** What a sentence about a choice needs: numbers, and names as they stand inside a sentence. */
export type Told = {
  /** Quality held on fewer than 35 projects, so it is said of these jobs only. */
  onTheseJobs?: boolean
  /** The whole jobs that were right with it and without it. */
  right?: { with: number; without: number; of: number }
  /** The change of all examples together, in per cent, and what it is of; no change while it is too early to tell. */
  change?: number
  metric?: string
  /** How far the recording is, while it is only a first part. */
  first?: FirstPart
  /** True for a way without any tool. */
  plain?: boolean
  /** What the output lost, of the facts that the test looks for. */
  facts?: { lost: number; of: number; kept: Words }
  /** A loss is proven, or it is not proven that there is none; without it nobody checked. */
  loss?: 'proven' | 'open'
  /** A named loss, with what whole jobs saved. */
  named?: Named & { how?: Words }
  examples: number
  /** Whole jobs with it are proven to stay as good. */
  held?: boolean
  /** How many questions the table asks at once. */
  questions: number
  behind?: Words
  check?: string
  waits?: Waits
}

type Say = (en: string, pt: string) => string
type Tell = (language: LanguageId, told: Told, say: Say) => string

/** One question of the rule: what it asks, what a no is called, the sentence about it and what is missing then. */
type Question = { asks: Words; no: Words; why: Tell; missing: Tell }

type Ways = Record<'down' | 'up', Words>

/** How a change is said, by what it is of. */
const WAYS: Record<string, Ways> = {
  tokens: {
    down: { en: 'less to read', 'pt-br': 'menos para ler' },
    up: { en: 'more to read', 'pt-br': 'mais para ler' },
  },
  [COST]: {
    down: { en: 'cheaper', 'pt-br': 'mais barato' },
    up: { en: 'more expensive', 'pt-br': 'mais caro' },
  },
}
const OTHER_WAYS: Ways = { down: { en: 'less', 'pt-br': 'menos' }, up: { en: 'more', 'pt-br': 'mais' } }

/** What a change is called, by what it is of: less to read, or cheaper. */
export const wayWords = (metric: string, change: number): Words =>
  (WAYS[metric] ?? OTHER_WAYS)[change < 0 ? 'down' : 'up']

/** What a proven tool saves; only a change of the price of whole jobs is called cheaper. */
export function savedWords(language: LanguageId, metric: string, change: number): string {
  const said = metric === COST && language === 'pt-br' ? 'mais barata' : wayWords(metric, change)[language]
  return `${share(language, change)} ${said}`
}

const sized: Tell = (language, { change = 0, metric = '' }) =>
  `${share(language, change)} ${wayWords(metric, change)[language]}`

const but =
  (rest: Tell): Tell =>
  (language, told, say) =>
    `${sized(language, told, say)}, ${say('but', 'mas')} ${rest(language, told, say)}.`

const same =
  (en: string, pt: string): Tell =>
  (_language, _told, say) =>
    say(en, pt)

const other = (language: LanguageId, { behind }: Told, say: Say): string =>
  behind?.[language] ?? say('a simple way', 'um jeito simples')

const lost: Tell = (language, { facts, loss, metric }, say) => {
  if (loss && metric === COST)
    return loss === 'open'
      ? say('it may make more mistakes', 'pode errar mais')
      : say('the work gets worse', 'o trabalho piora')
  if (loss === 'open') return say('something may be lost', 'algo pode se perder')
  if (!loss) return say('nobody checked what is lost', 'ninguém conferiu o que se perde')
  if (!facts || facts.lost === 0) return say('something is lost', 'algo se perde')
  const { said, mild } = lossWords(language, facts.lost / facts.of, facts.kept[language])
  const [gone, all] = [int(language, facts.lost), int(language, facts.of)]
  return mild
    ? say(`${gone} of ${all} ${facts.kept.en} are lost`, `${gone} de ${all} ${facts.kept['pt-br']} se perdem`)
    : `${said} (${gone} ${say('of', 'de')} ${all})`
}

/** What got worse in whole jobs, by the measure or the check that the benchmark names. */
const worse: Tell = (_language, { check = '', plain }, say) => {
  const it = plain ? 'ele' : 'ela'
  if (check.startsWith('cost')) return say('it costs more', `${it} custa mais`)
  return /^(total )?time|^latency/.test(check)
    ? say('it takes longer', `${it} demora mais`)
    : say('the work gets worse', 'o trabalho piora')
}

/** The reasons that doubt the saving itself, so its number carries no colour. */
export const DOUBTS = new Set(['no-saving', 'fragile', 'luck'])

/** What a way of our own waits for, by its name in the table. The rule neither turns it on nor speaks against it. */
export const WAITS: Record<Waits, { word: Words; why: Words; missing: Words }> = {
  'second recording': {
    word: { en: 'Not on yet, one more recording first', 'pt-br': 'Ainda desligado, falta uma gravação' },
    why: {
      en: 'its plan wants a second recording first, with jobs in which something that is missing could help',
      'pt-br':
        'o plano dele pede antes uma segunda gravação, com tarefas em que algo que falta poderia ajudar',
    },
    missing: {
      en: 'A second recording that finds no loss.',
      'pt-br': 'Uma segunda gravação que não ache perda.',
    },
  },
  person: {
    word: { en: 'Your choice', 'pt-br': 'Você decide' },
    why: {
      en: 'we never turn it on by ourselves, whatever the numbers are',
      'pt-br': 'nós nunca o ligamos sozinhos, sejam quais forem os números',
    },
    missing: { en: 'Your yes. Nothing turns it on by itself.', 'pt-br': 'O seu sim. Nada o liga sozinho.' },
  },
}

/** The words that say what got worse, by the reason; none for a loss under 2%, which is almost none on every page. */
export const HURTS: Record<string, Tell> = {
  'no-quality': (language, told, say) => {
    const { facts, loss } = told
    const tiny = facts && facts.lost > 0 && lossWords(language, facts.lost / facts.of, '').mild
    return loss === 'proven' && !tiny ? lost(language, told, say) : ''
  },
  'loses-in-whole-jobs': worse,
}

/** The questions of the rule by the reason that a no gives, each in plain words. */
export const QUESTIONS: Record<string, Question> = {
  mixed: {
    asks: { en: 'Is the test about one job only?', 'pt-br': 'O teste é sobre uma tarefa só?' },
    no: { en: 'Several jobs in one test', 'pt-br': 'Várias tarefas num teste só' },
    why: same(
      'This test mixes several jobs, so it says nothing about one of them.',
      'Este teste mistura várias tarefas, então não diz nada sobre uma delas.',
    ),
    missing: same('A test of one job alone.', 'Um teste de uma tarefa só.'),
  },
  'too-few': {
    asks: {
      en: 'Are there enough independent examples?',
      'pt-br': 'Há exemplos independentes suficientes?',
    },
    no: { en: 'Too few examples', 'pt-br': 'Poucos exemplos' },
    why: (language, { examples }, say) =>
      say(
        `Only ${int(language, examples)} independent examples, too few to say.`,
        `Só ${int(language, examples)} exemplos independentes, poucos para dizer.`,
      ),
    missing: same('More independent examples.', 'Mais exemplos independentes.'),
  },
  'first-part': {
    asks: { en: 'Is the recording complete?', 'pt-br': 'A gravação está completa?' },
    no: { en: 'Only a first part yet', 'pt-br': 'Só uma primeira parte' },
    why: (language, told, say) => {
      const { change, first } = told
      const part = say('only a first part is recorded', 'só uma primeira parte está gravada')
      if (change === undefined)
        return `${say('No clear saving so far', 'Sem economia clara até agora')}: ${first ? recordedWords(language, first) : part}.`
      const pairs =
        first &&
        say(
          `, ${int(language, first.pairs)} of ${int(language, first.of)} pairs`,
          `, ${int(language, first.pairs)} de ${int(language, first.of)} pares`,
        )
      return `${sized(language, told, say)} ${say('so far, but', 'até agora, mas')} ${part}${pairs ?? ''}.`
    },
    missing: same('The rest of the recording.', 'O resto da gravação.'),
  },
  'no-saving': {
    asks: {
      en: 'Is it shorter or cheaper in most examples, by more than chance explains?',
      'pt-br': 'Encurta ou barateia na maioria dos exemplos, mais do que o acaso explica?',
    },
    no: { en: 'No clear saving', 'pt-br': 'Sem economia clara' },
    why: (language, told, say) => {
      const { change = 0 } = told
      if (isSlight(change)) return say('Almost nothing changes.', 'Quase nada muda.')
      return change > 0
        ? `${sized(language, told, say)}.`
        : but(same('that may be chance', 'pode ser acaso'))(language, told, say)
    },
    missing: same(
      'A saving in most examples that is more than chance.',
      'Uma economia na maioria dos exemplos, maior que o acaso.',
    ),
  },
  'no-quality': {
    asks: { en: 'Is nothing lost?', 'pt-br': 'Nada se perde?' },
    no: { en: 'Something is lost', 'pt-br': 'Algo se perde' },
    why: but(lost),
    missing: (_language, { metric }, say) =>
      metric === COST
        ? say('Work that stays as good.', 'Um trabalho que siga igual.')
        : say('An output that loses nothing.', 'Uma saída que não perde nada.'),
  },
  fragile: {
    asks: {
      en: 'Does the answer stay the same without any single example?',
      'pt-br': 'A resposta continua a mesma sem qualquer um dos exemplos?',
    },
    no: { en: 'Hangs on one example', 'pt-br': 'Depende de um exemplo' },
    why: but(
      same('one example more or less changes the answer', 'um exemplo a mais ou a menos muda a resposta'),
    ),
    missing: same(
      'More examples, so that no single one decides.',
      'Mais exemplos, para que nenhum decida sozinho.',
    ),
  },
  'simpler-way': {
    asks: {
      en: 'Is it proven better than a simple way without the tool?',
      'pt-br': 'Está provado que ganha de um jeito simples, sem a ferramenta?',
    },
    no: { en: 'A simple way may do as well', 'pt-br': 'Um jeito simples pode bastar' },
    why: but((language, told, say) =>
      say(`${other(language, told, say)} may do as well`, `${other(language, told, say)} pode bastar`),
    ),
    missing: (language, told, say) =>
      say(
        `A proven win against ${other(language, told, say)}.`,
        `Ganhar, com prova, de ${other(language, told, say)}.`,
      ),
  },
  luck: {
    asks: {
      en: 'Is luck ruled out when the questions about all tools count together?',
      'pt-br': 'A sorte está descartada quando as perguntas sobre todas as ferramentas contam juntas?',
    },
    no: { en: 'May be luck', 'pt-br': 'Pode ser sorte' },
    why: but((language, { questions }, say) =>
      say(
        `among ${int(language, questions)} comparisons one can look good by luck`,
        `entre ${int(language, questions)} comparações uma pode parecer boa por sorte`,
      ),
    ),
    missing: same('More examples, to rule out luck.', 'Mais exemplos, para descartar a sorte.'),
  },
  'loses-in-whole-jobs': {
    asks: {
      en: 'Are whole jobs with Claude free of a proven loss in quality, price or time?',
      'pt-br': 'Tarefas inteiras com o Claude ficam sem perda comprovada de qualidade, preço ou tempo?',
    },
    no: { en: 'Loses in whole jobs', 'pt-br': 'Perde em tarefas inteiras' },
    why: but(
      (language, told, say) =>
        `${say('in whole jobs with Claude', 'em tarefas inteiras com o Claude')} ${worse(language, told, say)}`,
    ),
    missing: same(
      'Whole jobs with Claude without a proven loss.',
      'Tarefas inteiras com o Claude sem perda comprovada.',
    ),
  },
  candidate: {
    asks: {
      en: 'Did Claude do whole jobs with this version of the tool?',
      'pt-br': 'O Claude já fez tarefas inteiras com esta versão da ferramenta?',
    },
    no: { en: 'Whole job not tested yet', 'pt-br': 'Tarefa inteira ainda sem teste' },
    why: (language, told, say) =>
      `${sized(language, told, say)}, ${
        told.metric !== COST
          ? say('and nothing is lost', 'e nada se perde')
          : told.onTheseJobs
            ? say('and these jobs still pass', 'e estas tarefas continuam passando')
            : say('and the work stays as good', 'e o trabalho segue igual')
      }.`,
    missing: (_language, { plain }, say) =>
      say(
        'A test in which Claude does whole jobs without and with it.',
        `Um teste em que o Claude faz tarefas inteiras sem e com ${plain ? 'esse comando' : 'ela'}.`,
      ),
  },
  'not-held-in-whole-jobs': {
    asks: {
      en: 'Is it proven that these whole jobs stay as good?',
      'pt-br': 'Está comprovado que essas tarefas inteiras continuam tão boas?',
    },
    no: { en: 'Whole jobs may get worse', 'pt-br': 'Tarefas inteiras podem piorar' },
    why: but((language, { right }, say) => {
      if (!right)
        return say(
          'whole jobs with Claude do not exclude that the work gets worse',
          'as tarefas inteiras com o Claude não excluem que o trabalho piore',
        )
      const [own, without, of] = [right.with, right.without, right.of].map((count) => int(language, count))
      return say(
        `of ${of} whole jobs with Claude ${own} were right with the tool and ${without} without it, which does not exclude a loss`,
        `de ${of} tarefas inteiras com o Claude, ${own} saíram certas com a ferramenta e ${without} sem ela, o que não exclui uma perda`,
      )
    }),
    missing: same(
      'Whole jobs in which only this call changes, and a loss is excluded.',
      'Tarefas inteiras em que só esta chamada muda, e uma perda fica excluída.',
    ),
  },
  'ours-fewer-right': {
    asks: {
      en: 'If it is ours: were at least as many whole jobs right with it as without it?',
      'pt-br': 'Se é nosso: pelo menos tantas tarefas inteiras saíram certas com ele quanto sem ele?',
    },
    no: { en: 'Ours, and fewer jobs right', 'pt-br': 'É nosso, e menos tarefas certas' },
    why: but(
      same(
        'fewer whole jobs were right with it, and for a way of our own one less is too many',
        'menos tarefas inteiras saíram certas com ele, e num jeito nosso uma a menos já é demais',
      ),
    ),
    missing: same(
      'A recording with at least as many right jobs as without it.',
      'Uma gravação com pelo menos tantas tarefas certas quanto sem ele.',
    ),
  },
  'ours-not-beside': {
    asks: {
      en: 'If it is ours: was it tested beside the best way of somebody else?',
      'pt-br': 'Se é nosso: foi testado ao lado do melhor jeito de outra pessoa?',
    },
    no: { en: 'Ours, and not tested beside the best one', 'pt-br': 'É nosso, e sem teste ao lado do melhor' },
    why: but(
      same(
        'no test has our way beside the one that is already on for this job',
        'nenhum teste tem o nosso jeito ao lado do que já está ligado para esta tarefa',
      ),
    ),
    missing: same(
      'One test with both, in which ours saves at least as much.',
      'Um teste com os dois, em que o nosso economize pelo menos tanto.',
    ),
  },
  'better-side': {
    asks: {
      en: 'Does no other setting in the same test save more?',
      'pt-br': 'Nenhuma outra opção do mesmo teste economiza mais?',
    },
    no: { en: 'Another setting saves more', 'pt-br': 'Outra opção economiza mais' },
    why: but((language, told, say) =>
      say(
        `in the same test ${other(language, told, say)} saves more`,
        `no mesmo teste ${other(language, told, say)} economiza mais`,
      ),
    ),
    missing: (language, told, say) =>
      say(
        `To save more than ${other(language, told, say)}.`,
        `Economizar mais que ${other(language, told, say)}.`,
      ),
  },
  'ours-waits': {
    asks: {
      en: 'If it is ours: has everything happened that its plan wants first?',
      'pt-br': 'Se é nosso: já aconteceu tudo o que o plano dele pede antes?',
    },
    no: { en: 'Ours, and not on yet', 'pt-br': 'É nosso, e ainda desligado' },
    why: but((language, { waits = 'person' }) => WAITS[waits].why[language]),
    missing: (language, { waits = 'person' }) => WAITS[waits].missing[language],
  },
  'named-loss': {
    asks: {
      en: 'Do whole jobs save although the text loses named things?',
      'pt-br': 'As tarefas inteiras economizam mesmo com o texto perdendo coisas com nome?',
    },
    no: { en: 'A named loss', 'pt-br': 'Uma perda com nome' },
    why: (language, { named }, say) => {
      if (!named) return say('Something with a name is lost.', 'Algo com nome se perde.')
      const [jobs, saved] = [int(language, named.examples), share(language, named.change)]
      const how = named.how ? `, ${named.how[language]},` : ''
      const whole = say(
        `${jobs} jobs with Claude${how} cost ${saved} less together and were as good.`,
        `${jobs} tarefas com o Claude${how} custaram juntas ${saved} menos e saíram tão certas quanto antes.`,
      )
      return `${whole} ${say('The text alone loses', 'O texto sozinho perde')} ${lostParts(language, named.parts)}.`
    },
    missing: same(
      'Your yes to this loss. Nothing calls it by itself.',
      'O seu sim a essa perda. Nada chama sozinho.',
    ),
  },
}

/** The sentence about a tool that answered every question with yes. It says nothing of time, which no question proves. */
export const PROVEN: Tell = (language, told, say) => {
  const jobs = told.onTheseJobs
    ? say('these jobs with Claude', 'estas tarefas com o Claude')
    : say('whole jobs with Claude', 'tarefas inteiras com o Claude')
  const said = [
    sized(language, told, say),
    ...(told.metric === COST ? [] : [say('nothing is lost', 'nada se perde')]),
    ...(told.held ? [say(`${jobs} stay as good`, `${jobs} continuam tão boas`)] : []),
  ]
  const last = said.length > 1 ? said.pop() : undefined
  return `${said.join(', ')}${last ? `, ${say('and', 'e')} ${last}` : ''}.`
}

/** What follows the sentence about a choice: the kinds of example that it leaves out, and a cost without a number. */
export function besides(language: LanguageId, except: Words[], notCounted?: Words): string[] {
  const names = except.map((name) => name[language]).join(', ')
  const cost = notCounted?.[language]
  const all = [
    names && (language === 'en' ? `Not clear for: ${names}.` : `Não é claro para: ${names}.`),
    cost && (language === 'en' ? `Not counted: ${cost}.` : `Fora da conta: ${cost}.`),
  ]
  return all.flatMap((sentence) => sentence || [])
}

/** The time that a tool needs, while nobody measured it for every one or for some of them. */
export const UNTIMED: Record<'all' | 'some', Words> = {
  all: {
    en: 'Still to measure: how long each tool takes to answer.',
    'pt-br': 'Falta medir: quanto tempo cada ferramenta demora para responder.',
  },
  some: {
    en: 'Still to measure: how long some of the tools take to answer.',
    'pt-br': 'Falta medir: quanto tempo algumas ferramentas demoram para responder.',
  },
}

/** A small share of a price, always with one digit after the point. */
export const ofPrice = (language: LanguageId, value: number): string => `${decimal(language, value, 1)}%`

/** The commands that read files. */
const READ_FILES = new Set(['cat', 'sed'])

/** What the largest commands without a shorter way make of the price, each at most. */
function withoutAWay(language: LanguageId, without: Ceiling['without']): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const one = without.length === 1
  const parts = without
    .map(
      ({ command, share: part }) =>
        `${t('up to', 'até')} ${share(language, part)} ${t('through', 'pelo')} \`${command}\``,
    )
    .join(t(' and ', ' e '))
  const files = one
    ? t('It reads files, and ', 'Ele lê arquivos, e ')
    : t('They read files, and ', 'Eles leem arquivos, e ')
  const none = t(
    `we know no shorter way for ${one ? 'it' : 'them'} that keeps everything.`,
    `não conhecemos um jeito mais curto para ${one ? 'ele' : 'eles'} que guarde tudo.`,
  )
  const reads = without.every(({ command }) => READ_FILES.has(command))
  return `${parts}. ${reads ? `${files}${none}` : capital(none)}`
}

/** A share of a price in words, where a half is called so. */
const halfOr = (language: LanguageId, value: number): string =>
  Math.abs(value - 50) < 2.5 ? { en: 'Half', 'pt-br': 'Metade' }[language] : share(language, value)

/** What the text at the beginning of a session costs, said only where it is the largest part of the price. */
function beginningOf(language: LanguageId, parts: Ceiling['parts']): string {
  if (!parts || parts.beginning < Math.max(parts.read, parts.written, parts.reasoning)) return ''
  const part = halfOr(language, parts.beginning)
  return language === 'en'
    ? `${part} of that price is what Claude Code sends before it starts: its rules, its tools and your request. `
    : `${part} desse preço é o que o Claude Code manda antes de começar: as regras e as ferramentas dele e o seu pedido. `
}

const SOON: Words = {
  en: 'within an hour of another session in the same folder',
  'pt-br': 'até uma hora depois de outra sessão na mesma pasta',
}

/** The part of the beginning when another session with the same one was there shortly before. */
export const soonAfterWords = (language: LanguageId, beginning: number): string =>
  `${ofPrice(language, beginning)} ${SOON[language]}`

/** The same as a sentence that stands alone, with what it holds for. */
const soonAfterSaid = (language: LanguageId, beginning: number): string =>
  language === 'en'
    ? `With a subscription, what Claude Code sends before it starts is ${ofPrice(language, beginning)} of the price ${SOON.en}.`
    : `Com uma assinatura, o que o Claude Code manda antes de começar é ${ofPrice(language, beginning)} do preço ${SOON['pt-br']}.`

/**
 * What usual jobs can save at most: the number, the sentence that goes on after it, the reason, when the largest
 * part gets smaller, and what follows.
 */
export function atMost(
  language: LanguageId,
  {
    most,
    read,
    without,
    parts,
    soonAfter,
  }: Pick<Ceiling, 'most' | 'read' | 'without' | 'parts' | 'soonAfter'>,
): Record<'figure' | 'says' | 'because' | 'soon' | 'follows', string> {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const [reads, commands] = [share(language, read), withoutAWay(language, without)]
  const beginning = beginningOf(language, parts)
  return {
    figure: ofPrice(language, most),
    says: t(
      'is the most that all shorter ways without a loss, together, can take off the price of a usual job with Claude.',
      'é o máximo que todos os jeitos mais curtos sem perda, juntos, tiram do preço de uma tarefa comum com o Claude.',
    ),
    because: t(
      `${beginning}What Claude reads is ${reads}${beginning ? '' : ' of that price'}: ${commands}`,
      `${beginning}O que o Claude lê é ${reads}${beginning ? '' : ' desse preço'}: ${commands}`,
    ),
    soon: soonAfter ? soonAfterSaid(language, soonAfter.parts.beginning) : '',
    follows: t(
      'Whoever promises more than that for a whole job has to show it in whole jobs.',
      'Quem promete mais que isso para uma tarefa inteira precisa mostrar isso em tarefas inteiras.',
    ),
  }
}

import {
  EXAM,
  LOG_STAT,
  type Exam,
  type FlavorId,
  type CutKind,
  type Length,
} from '../../../src/data/flavor-lengths.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { share } from '../score/words.ts'

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

/** What a whole job costs less, or a text gets shorter; only the first is money. */
export const cheaperJob = (change: number): Words => ({
  en: `${share('en', change)} cheaper job`,
  'pt-br': `tarefa ${share('pt-br', change)} mais barata`,
})
export const shorterText = (change: number): Words => ({
  en: `${share('en', change)} shorter text`,
  'pt-br': `texto ${share('pt-br', change)} mais curto`,
})

/** What was right: whole jobs, or single answers about a text. */
export const JOBS: Words = { en: 'jobs right', 'pt-br': 'tarefas certas' }
export const ANSWERS: Words = { en: 'answers right', 'pt-br': 'respostas certas' }

export const ofAll = (of: Words, right: number, all: number): Words => ({
  en: `${int('en', right)} of ${int('en', all)} ${of.en}`,
  'pt-br': `${int('pt-br', right)} de ${int('pt-br', all)} ${of['pt-br']}`,
})

export const UNTESTED: Words = { en: 'whole job not tested', 'pt-br': 'tarefa inteira ainda sem teste' }
export const UNASKED: Words = { en: 'Claude not asked yet', 'pt-br': 'ainda sem perguntar ao Claude' }

const STILL: Record<Length['still']['what'], { pt: string; all: 'todos os' | 'todas as' }> = {
  values: { pt: 'valores', all: 'todos os' },
  paths: { pt: 'caminhos', all: 'todos os' },
  names: { pt: 'nomes', all: 'todos os' },
  'changed lines': { pt: 'linhas alteradas', all: 'todas as' },
  lines: { pt: 'linhas', all: 'todas as' },
  links: { pt: 'links', all: 'todos os' },
  facts: { pt: 'fatos', all: 'todos os' },
}

/** How much of a text is still in its short form. */
export function stillThere({ there, of, what }: Length['still']): Words {
  const { pt, all } = STILL[what]
  if (there === of)
    return { en: `all ${int('en', of)} ${what} kept`, 'pt-br': `ficam ${all} ${int('pt-br', of)} ${pt}` }
  return {
    en: `${int('en', there)} of ${int('en', of)} ${what} kept`,
    'pt-br': `ficam ${int('pt-br', there)} de ${int('pt-br', of)} ${pt}`,
  }
}

/** The work of a command for which no tool was tested. */
const WORK: Partial<Record<string, Words>> = {
  'git blame': { en: 'See who wrote each line', 'pt-br': 'Ver quem escreveu cada linha' },
  grep: { en: 'Search for a text in files', 'pt-br': 'Procurar um texto em arquivos' },
  'git grep': { en: 'Search the files of a repository', 'pt-br': 'Procurar nos arquivos do repositório' },
  rg: { en: 'Search with ripgrep', 'pt-br': 'Procurar com o ripgrep' },
  'git log': { en: 'Read the history of a project', 'pt-br': 'Ler o histórico de um projeto' },
  'git ls-files': { en: 'List the files of a repository', 'pt-br': 'Listar os arquivos do repositório' },
  'grep -l': { en: 'List the files that have a text', 'pt-br': 'Listar os arquivos que têm um texto' },
  'git status --short': { en: 'See which files changed', 'pt-br': 'Ver quais arquivos mudaram' },
  'wc -l': { en: 'Count the lines of files', 'pt-br': 'Contar as linhas de arquivos' },
  'several commands': {
    en: 'Lines of several commands',
    'pt-br': 'Linhas com vários comandos',
  },
}

/** What somebody does with a command; one without words of ours keeps its own name. */
export const workOf = (command: string, known?: Words): Words => known ?? WORK[command] ?? both(() => command)

const CONTEXT: Words = {
  en: 'Ours leaves out the unchanged lines around a change.',
  'pt-br': 'A nossa deixa de fora as linhas sem mudança em volta de uma mudança.',
}

/** Why the form for logs asks first, in the few words that stand beside its price. */
export const CUT_TEXTS: Words = {
  en: 'some times, paths and addresses cut in the middle',
  'pt-br': 'algumas horas, caminhos e endereços cortados no meio',
}

/** What a form of ours leaves out on purpose. */
export const LEFT_OUT: Partial<Record<FlavorId, Words>> = {
  'git diff': CONTEXT,
  'git show': CONTEXT,
  'pasted log': {
    en: 'We chose what to look for after the form was made. Setsuzoku uses it only after it made the same log again, byte for byte. It is not faster: the first words come later. Against logzip no lower price is proven. Measured with logs of 3 to 30 KB.',
    'pt-br':
      'Escolhemos o que procurar depois de fazer a forma. O Setsuzoku só a usa depois de refazer o mesmo log, byte por byte. Ela não é mais rápida: as primeiras palavras chegam depois. Contra o logzip, nenhum preço menor está provado. Medida com logs de 3 a 30 KB.',
  },
}

const CUT_KINDS: Record<CutKind, Words> = {
  times: { en: 'clock times', 'pt-br': 'horas' },
  pairs: { en: 'name=value pairs', 'pt-br': 'pares nome=valor' },
  paths: { en: 'paths', 'pt-br': 'caminhos' },
  addresses: { en: 'network addresses', 'pt-br': 'endereços de rede' },
}

/** What a reader has to put together, and what else the same count looked for. */
export const cutOf = (cut: NonNullable<Length['cut']>, still: Length['still']): Words => {
  const kinds = [cut.times, cut.pairs, cut.paths, cut.addresses]
  const whole = kinds.reduce((sum, { of }) => sum + of, 0)
  const lost = kinds.reduce((sum, one) => sum + one.lost, 0)
  const said = (id: keyof Words, out: string) => {
    const one = (kind: CutKind) =>
      `${int(id, cut[kind].lost)} ${out} ${int(id, cut[kind].of)} ${CUT_KINDS[kind][id]}`
    return [`${one('times')}, ${one('pairs')}, ${one('paths')}`, one('addresses')]
  }
  const others = (id: keyof Words) => [int(id, still.there - (whole - lost)), int(id, still.of - whole)]
  const [there, all] = others('en')
  const [la, todos] = others('pt-br')
  return {
    en: `Some texts are cut in the middle, and Claude puts them together: ${said('en', 'of').join(' and ')}. Of the other facts, ${there} of ${all} are there.`,
    'pt-br': `Alguns textos ficam cortados no meio, e o Claude os junta: ${said('pt-br', 'de').join(' e ')}. Dos outros fatos, ${la} de ${todos} estão lá.`,
  }
}

/** What a count of a short form did not find again. */
export const goneOf = ({ lost, of }: NonNullable<Length['gone']>): Words => ({
  en: `Of ${int('en', of)} other facts, ${int('en', lost)} are gone.`,
  'pt-br': `De ${int('pt-br', of)} outros fatos, ${int('pt-br', lost)} sumiram.`,
})

/** How Claude answered from the short text and from the whole one. */
export const RIGHT_ANSWERS = ({ short, plain, of }: Record<'short' | 'plain' | 'of', number>): Words => ({
  en: `Claude answered ${int('en', short)} of ${int('en', of)} right from the short text, and ${int('en', plain)} from the full one.`,
  'pt-br': `O Claude acertou ${int('pt-br', short)} de ${int('pt-br', of)} com o texto curto, e ${int('pt-br', plain)} com o completo.`,
})

/** Said where the short text has more right answers, so that nobody reads it as better work. */
export const TOLD_APART: Words = {
  en: 'More right ones here do not prove better work.',
  'pt-br': 'Mais acertos aqui não provam um trabalho melhor.',
}

/** The names of the links to what no page of this site shows. */
export const COUNTED_AT: Record<'answers' | 'exam' | 'lengths', Words> = {
  exam: { en: 'The count of 28 December', 'pt-br': 'A contagem de 28 de dezembro' },
  answers: { en: 'The questions to Claude', 'pt-br': 'As perguntas ao Claude' },
  lengths: { en: 'How we counted', 'pt-br': 'Como contamos' },
}

/** What another tool did with the same outputs, where nothing of them is gone and nothing got shorter. */
export const NOTHING_GONE: Words = { en: 'loses nothing', 'pt-br': 'não perde nada' }
export const SAME_TEXT: Words = { en: 'same text as without it', 'pt-br': 'o mesmo texto de sem ela' }

/** Said where the other tool prints less than ours only because its text leaves facts out. */
export const LESS_BY_LOSS: Words = {
  en: 'It prints less than ours because it leaves facts out.',
  'pt-br': 'Imprime menos que a nossa porque deixa fatos de fora.',
}

export const losesFacts = ({ lost, of }: Exam['rtk']): Words => ({
  en: `loses ${int('en', lost)} of ${int('en', of)} facts`,
  'pt-br': `perde ${int('pt-br', lost)} de ${int('pt-br', of)} fatos`,
})

/** Which count a row of the exam rests on, for both of its sides. */
export const EXAMINED: Words = both((language) =>
  language === 'en'
    ? `Both sides come from one count: ${EXAM.projects} projects, 28 December 2026, no model. Its tokens (o200k) are not the count of Claude.`
    : `Os dois lados vêm de uma só contagem: ${EXAM.projects} projetos, 28 de dezembro de 2026, sem modelo. Os tokens (o200k) não são a contagem do Claude.`,
)

/** Said where another tool has its number from a test of its own and ours from another. */
export const TWO_TESTS: Words = {
  en: 'The other tool and ours have each their own test, both linked below.',
  'pt-br': 'A outra ferramenta e a nossa têm cada uma o seu teste, os dois ligados abaixo.',
}

export const LOST_MEANS: Words = {
  en: 'A fact is a name, an id, a number or a line of text. It counts as lost when the printed text does not have it; rtk often says how to get the rest.',
  'pt-br':
    'Um fato é um nome, um id, um número ou uma linha de texto. Conta como perdido quando o texto impresso não o tem; o rtk muitas vezes diz como obter o resto.',
}

/** What the length alone cannot say about a form of the exam. */
export const EXAM_MORE: Partial<Record<FlavorId, Words>> = {
  'git log': both((language) => {
    const shorter = `${LOG_STAT.shorter.toLocaleString(language)}%`
    return language === 'en'
      ? `\`git log --stat\` is ${shorter} shorter with all ${int(language, LOG_STAT.facts)} facts, and rtk leaves it as it is. A format flag of git can be shorter than ours, but leaves out the address and the hour.`
      : `\`git log --stat\` fica ${shorter} mais curto com os ${int(language, LOG_STAT.facts)} fatos, e o rtk o deixa como está. Uma opção de formato do git pode ser mais curta que a nossa, mas deixa de fora o endereço e a hora.`
  }),
  'grep -l': {
    en: 'Counted on `grep -l` and `git diff --name-only`. It has one switch together with lines of several commands.',
    'pt-br':
      'Contado em `grep -l` e `git diff --name-only`. Tem uma só chave junto com as linhas de vários comandos.',
  },
  'git status --short': {
    en: 'The long form of `git status` stays as it is.',
    'pt-br': 'A forma longa do `git status` fica como está.',
  },
  'several commands': {
    en: 'A `git diff` or `git show` in such a line keeps its unchanged lines, and gets only a shorter head for each file.',
    'pt-br':
      'Um `git diff` ou `git show` numa linha dessas mantém as linhas sem mudança, e só ganha um cabeçalho mais curto por arquivo.',
  },
}

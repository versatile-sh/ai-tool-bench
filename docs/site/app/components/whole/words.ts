import { PROGRAM } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { Ending, Moved, WholeId } from './data.server.ts'

/** The colour and the few words of each ending; the number stands beside them. */
export const ENDINGS: Record<Ending, { tone: Tone; says: Words }> = {
  cheaper: {
    tone: 'good',
    says: { en: 'Cheaper, and the work held up', 'pt-br': 'Mais barato, e o trabalho se manteve' },
  },
  risky: {
    tone: 'even',
    says: { en: 'Cheaper, but it may make more mistakes', 'pt-br': 'Mais barato, mas pode errar mais' },
  },
  open: {
    tone: 'even',
    says: { en: 'No saving is proven', 'pt-br': 'Nenhuma economia está provada' },
  },
  dearer: { tone: 'bad', says: { en: 'More expensive', 'pt-br': 'Mais caro' } },
  lost: { tone: 'bad', says: { en: 'Fewer jobs were right', 'pt-br': 'Menos tarefas certas' } },
}

/** What a price did, after its number. */
export const MOVED: Record<Moved, Words> = {
  less: { en: 'cheaper', 'pt-br': 'mais barato' },
  more: { en: 'more expensive', 'pt-br': 'mais caro' },
  open: { en: 'no clear difference', 'pt-br': 'sem diferença clara' },
}

export const TITLES: Record<WholeId, Words> = {
  overall: {
    en: `Everything of ${PROGRAM} on`,
    'pt-br': `Tudo do ${PROGRAM} ligado`,
  },
  'overall-usual-start': {
    en: `What we recommend of ${PROGRAM}`,
    'pt-br': `O que recomendamos do ${PROGRAM}`,
  },
}

/** What a test is called where the other one has the main place. */
export const BESIDE: Record<WholeId, Words> = {
  overall: { en: 'With the smaller start as well', 'pt-br': 'Também com o início menor' },
  'overall-usual-start': { en: 'With the usual start', 'pt-br': 'Com o início de sempre' },
}

/** The kinds of jobs of the test. */
export const KINDS: Record<string, Words> = {
  page: { en: 'Read a pasted web page', 'pt-br': 'Ler uma página da web colada' },
  code: { en: 'Find who calls a function', 'pt-br': 'Achar quem chama uma função' },
  commands: { en: 'History, search, list of files', 'pt-br': 'Histórico, busca, lista de arquivos' },
  data: { en: 'Read a pasted data file', 'pt-br': 'Ler um arquivo de dados colado' },
  change: { en: 'Give a function a new name', 'pt-br': 'Dar um novo nome a uma função' },
  plain: { en: 'Read one file', 'pt-br': 'Ler um arquivo' },
}

/** What takes each kind of job in the test of what we recommend. */
export const TAKES: Record<string, Words> = {
  page: {
    en: 'html-to-markdown and our form for pages',
    'pt-br': 'html-to-markdown e a nossa forma para páginas',
  },
  code: { en: 'Graphify and our search', 'pt-br': 'Graphify e a nossa busca' },
  data: { en: 'jq and our tables', 'pt-br': 'jq e as nossas tabelas' },
  commands: { en: 'our short forms', 'pt-br': 'as nossas formas curtas' },
  change: { en: 'our search, without a proven effect', 'pt-br': 'a nossa busca, sem efeito provado' },
  plain: { en: 'nothing helps here', 'pt-br': 'aqui nada ajuda' },
}

/** The two moments in which a job was priced. */
export const FIRST: Words = { en: 'First session', 'pt-br': 'Primeira sessão' }
export const AGAIN: Words = { en: 'Soon after another', 'pt-br': 'Logo depois de outra' }

/** What is at work in the jobs that read one file, where the smaller start is on. */
export const ONLY_START: Words = { en: ': only the smaller start', 'pt-br': ': só o início menor' }

/** What a reader could expect in a test and does not find there. */
export const NOT_IN: Partial<Record<WholeId, Words>> = {
  'overall-usual-start': {
    en: '`setsuzoku start` sets it up, and asks first about web pages. The form for pasted logs is not in this number.',
    'pt-br':
      'O `setsuzoku start` liga isso, e pergunta antes sobre as páginas da web. A forma para logs colados não está neste número.',
  },
}

/** What was on in each test, with the name of the tool that took the web pages. */
export const WAS_ON: Record<WholeId, Words> = {
  overall: {
    en: 'On was everything that you can switch on and that had lost no answers in our earlier tests. Web pages went through html-to-markdown. The version that we tested did not yet put link addresses back as the page wrote them.',
    'pt-br':
      'Estava ligado tudo o que você pode ligar e que não tinha perdido respostas nos nossos testes anteriores. As páginas da web passaram pelo html-to-markdown. A versão que testamos ainda não devolvia os endereços dos links como a página os escreveu.',
  },
  'overall-usual-start': {
    en: 'On was what has earned its place in our tests, but for the smaller start. `setsuzoku start` sets up the same, and asks for your yes to the two forms for web pages, which lose a little. Web pages went through html-to-markdown, and pages with form fields through our own form. The form for pasted logs is not in this test, and no job in it pastes a log.',
    'pt-br':
      'Estava ligado o que mereceu um lugar nos nossos testes, menos o início menor. O `setsuzoku start` liga o mesmo, e pede o seu sim para as duas formas de páginas da web, que perdem um pouco. As páginas da web passaram pelo html-to-markdown, e as páginas com campos de formulário pela nossa forma. A forma para logs colados não está neste teste, e nenhuma tarefa dele cola um log.',
  },
}

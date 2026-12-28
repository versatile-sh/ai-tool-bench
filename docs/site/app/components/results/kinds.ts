import type { Words } from '../../../src/data/status.ts'

export type KindId = 'compression' | 'files' | 'search' | 'changes' | 'memory' | 'people'

export type MeasureId = 'done' | 'facts' | 'cost' | 'time' | 'written' | 'text' | 'processor' | 'memory'

/** What a test of a text can measure, when no agent did a job with it. */
export const OF_A_TEXT: MeasureId[] = ['facts', 'text']

/** The names that results give to each measure of the list, the shares of work left out. */
export const MEASURED: Record<Exclude<MeasureId, 'done' | 'facts'>, string[]> = {
  cost: ['cost', 'cost in dollars'],
  time: ['total time in ms', 'time in ms'],
  written: ['output tokens'],
  text: ['tokens'],
  processor: ['processor time in ms'],
  memory: ['peak memory in KiB'],
}

/** Said instead of the time where the time of a test is the wait for the model. */
export const WAITED: Words = { en: 'Wait per job', 'pt-br': 'Espera por tarefa' }

/** The name of each measure above its two numbers. */
export const LABELS: Record<MeasureId, Words> = {
  done: { en: 'Work done right', 'pt-br': 'Trabalho certo' },
  facts: { en: 'Facts kept', 'pt-br': 'Fatos mantidos' },
  cost: { en: 'Price per job', 'pt-br': 'Preço por tarefa' },
  time: { en: 'Time per job', 'pt-br': 'Tempo por tarefa' },
  written: { en: 'Tokens written', 'pt-br': 'Tokens escritos' },
  text: { en: 'Tokens to read', 'pt-br': 'Tokens para ler' },
  processor: { en: 'Processor time', 'pt-br': 'Tempo de processador' },
  memory: { en: 'Memory', 'pt-br': 'Memória' },
}

/** The same measures in one or two words, for a narrow column and inside a sentence. */
export const SHORT: Record<MeasureId, Words> = {
  done: { en: 'Quality', 'pt-br': 'Qualidade' },
  facts: { en: 'Facts', 'pt-br': 'Fatos' },
  cost: { en: 'Price', 'pt-br': 'Preço' },
  time: { en: 'Time', 'pt-br': 'Tempo' },
  written: { en: 'Tokens', 'pt-br': 'Tokens' },
  text: { en: 'Tokens', 'pt-br': 'Tokens' },
  processor: { en: 'Processor', 'pt-br': 'Processador' },
  memory: { en: 'Memory', 'pt-br': 'Memória' },
}

/** A category and its measures in a fixed order. The ones with an address are the tabs of the AI tools. */
export type Kind = {
  id: KindId
  path?: string
  name: Words
  measures: MeasureId[]
}

export const KINDS: Kind[] = [
  {
    id: 'compression',
    path: '/ai',
    name: { en: 'Compression', 'pt-br': 'Compressão' },
    measures: ['done', 'cost', 'time', 'written'],
  },
  {
    id: 'files',
    path: '/ai/files',
    name: { en: 'Files and data', 'pt-br': 'Arquivos e dados' },
    measures: OF_A_TEXT,
  },
  {
    id: 'search',
    path: '/ai/search',
    name: { en: 'Code search', 'pt-br': 'Busca de código' },
    measures: ['done', 'cost', 'time', 'written'],
  },
  {
    id: 'changes',
    path: '/ai/changes',
    name: { en: 'Code changes', 'pt-br': 'Mudanças em código' },
    measures: ['done', 'cost', 'time', 'written'],
  },
  {
    id: 'memory',
    path: '/ai/memory',
    name: { en: 'Memory', 'pt-br': 'Memória' },
    measures: ['done', 'cost', 'time', 'written'],
  },
  {
    id: 'people',
    name: { en: 'Skills by person', 'pt-br': 'Skills por pessoa' },
    measures: ['done', 'cost', 'time', 'written'],
  },
]

/** The simple ways of doing the same as a tool, as they stand inside a sentence, by their name in the results. */
export const SIMPLER: Record<string, Words> = {
  'One plain sentence': { en: 'one plain sentence', 'pt-br': 'uma frase simples' },
  'Strips the HTML tags': { en: 'only stripping the HTML tags', 'pt-br': 'só tirar as tags do HTML' },
  'Removes JSON spacing': { en: 'only removing the JSON spacing', 'pt-br': 'só tirar os espaços do JSON' },
}

/** The categories that are a tab of the AI tools. */
export const TABS = KINDS.flatMap(({ path, ...kind }) => (path ? [{ ...kind, path }] : []))

/** The category that an address of the list stands for, in any language. */
export const kindAt = (plain: string) => TABS.find(({ path }) => path === plain) ?? TABS[0]!

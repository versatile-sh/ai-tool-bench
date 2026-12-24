import type { Words } from '../../../src/data/status.ts'

/** The three kinds of job that each library gets once. */
export const KINDS: { id: string; name: Words; what: Words }[] = [
  {
    id: 'understand',
    name: { en: 'Understand', 'pt-br': 'Entender' },
    what: { en: 'answer questions', 'pt-br': 'responder perguntas' },
  },
  {
    id: 'fix',
    name: { en: 'Fix', 'pt-br': 'Consertar' },
    what: { en: 'repair a real bug', 'pt-br': 'reparar um erro real' },
  },
  {
    id: 'build',
    name: { en: 'Build', 'pt-br': 'Criar' },
    what: { en: 'add a small feature', 'pt-br': 'adicionar uma função' },
  },
]

type Group = { id: string; name: Words; tests: Words[] }

/** The hidden tests of one job: a new function for links in picocolors. */
export const HIDDEN: Group[] = [
  {
    id: 'works',
    name: { en: 'Works', 'pt-br': 'Funciona' },
    tests: [
      { en: 'link with colors', 'pt-br': 'link com cores' },
      { en: 'link without colors', 'pt-br': 'link sem cores' },
      { en: "the library's own tests", 'pt-br': 'os testes da própria biblioteca' },
    ],
  },
  {
    id: 'careful',
    name: { en: 'Careful', 'pt-br': 'Cuidadoso' },
    tests: [
      { en: 'no address', 'pt-br': 'sem endereço' },
      { en: 'text equal to the address', 'pt-br': 'texto igual ao endereço' },
      { en: 'text that is a number', 'pt-br': 'texto que é um número' },
      { en: 'text that already has colors', 'pt-br': 'texto que já tem cores' },
      { en: 'the version for the browser', 'pt-br': 'a versão para o navegador' },
    ],
  },
  {
    id: 'safe',
    name: { en: 'Safe', 'pt-br': 'Seguro' },
    tests: [
      { en: 'an address cannot break out of the link', 'pt-br': 'um endereço não escapa do link' },
      { en: 'an address without colors is clean', 'pt-br': 'um endereço sem cores sai limpo' },
    ],
  },
]

import type { LanguageId } from '../../../src/languages.ts'

type Told = Record<LanguageId, { does: string; counts: string }>

const TOLD: Record<string, Told> = {
  'mattpocock-skills/grill-me': {
    en: { does: 'Asks until a vague plan is clear.', counts: 'the unspoken limits it respects' },
    'pt-br': {
      does: 'Pergunta até um plano vago ficar claro.',
      counts: 'os limites não ditos que ela respeita',
    },
  },
  'mattpocock-skills/grill-with-docs': {
    en: {
      does: 'Asks about a feature and writes the answers down.',
      counts: 'the unspoken wishes that get built',
    },
    'pt-br': {
      does: 'Pergunta sobre uma função e anota as respostas.',
      counts: 'os pedidos não ditos que viram código',
    },
  },
  'mattpocock-skills/tdd': {
    en: { does: 'Writes a failing test first, then the code.', counts: 'the planted faults its tests catch' },
    'pt-br': { does: 'Escreve o teste antes do código.', counts: 'os erros plantados que os testes pegam' },
  },
  'mattpocock-skills/improve-codebase-architecture': {
    en: {
      does: 'Looks for weak places in how the code is built.',
      counts: 'the planted weak places it finds',
    },
    'pt-br': {
      does: 'Procura pontos fracos na estrutura do código.',
      counts: 'os pontos fracos plantados que ela acha',
    },
  },
  'mattpocock-skills/handoff': {
    en: { does: 'Passes an unfinished job to the next agent.', counts: 'the tests that pass at the end' },
    'pt-br': {
      does: 'Passa uma tarefa pela metade ao próximo agente.',
      counts: 'os testes que passam no fim',
    },
  },
  'poteto-pstack/unslop': {
    en: { does: 'Takes the machine tone out of a text.', counts: 'the signs of a machine that are left' },
    'pt-br': { does: 'Tira o tom de máquina de um texto.', counts: 'os sinais de máquina que sobram' },
  },
  'poteto-pstack/typescript-best-practices': {
    en: { does: 'Changes code in strict TypeScript.', counts: 'the tests that pass, bad data included' },
    'pt-br': {
      does: 'Muda código em TypeScript estrito.',
      counts: 'os testes que passam, até com dado ruim',
    },
  },
  'poteto-pstack/blast-radius': {
    en: { does: 'Says what a change breaks somewhere else.', counts: 'its right answers, broken or safe' },
    'pt-br': {
      does: 'Diz o que uma mudança quebra em outro lugar.',
      counts: 'as respostas certas, quebra ou não quebra',
    },
  },
  'poteto-pstack/create-verification-skill': {
    en: {
      does: 'Builds a check that uses the program like a person.',
      counts: 'the versions it judges right',
    },
    'pt-br': {
      does: 'Cria uma checagem que usa o programa como gente.',
      counts: 'as versões que ela julga certo',
    },
  },
  'poteto-pstack/how': {
    en: { does: 'Explains how one part of the code works.', counts: 'the right answers it leads to' },
    'pt-br': {
      does: 'Explica como uma parte do código funciona.',
      counts: 'as respostas certas que ela permite dar',
    },
  },
  'addyosmani-agent-skills/code-review-and-quality': {
    en: { does: 'Reviews a change before it goes in.', counts: 'the planted defects it finds' },
    'pt-br': {
      does: 'Revisa uma mudança antes de ela entrar.',
      counts: 'os defeitos plantados que ela acha',
    },
  },
  'addyosmani-agent-skills/security-and-hardening': {
    en: { does: 'Closes the holes of a small service.', counts: 'the attacks it stops' },
    'pt-br': { does: 'Fecha as brechas de um serviço pequeno.', counts: 'os ataques que ela barra' },
  },
  'addyosmani-agent-skills/frontend-ui-engineering': {
    en: { does: 'Builds a small interface with all its states.', counts: 'the checks that pass' },
    'pt-br': {
      does: 'Monta uma tela pequena com todos os estados.',
      counts: 'as checagens que passam',
    },
  },
  'addyosmani-agent-skills/performance-optimization': {
    en: { does: 'Finds what makes a program slow.', counts: 'the planted extra work that is gone' },
    'pt-br': { does: 'Acha o que deixa um programa lento.', counts: 'o trabalho inútil plantado que some' },
  },
  'addyosmani-agent-skills/spec-driven-development': {
    en: { does: 'Writes down what to build before the code.', counts: 'the unspoken wishes that get built' },
    'pt-br': {
      does: 'Escreve o que fazer antes do código.',
      counts: 'os pedidos não ditos que viram código',
    },
  },
}

/** What a skill does and what its test counts. A skill without words of ours shows the words of its plan, in English. */
export const told = (language: LanguageId, id: string, promise: string, counts: string) =>
  TOLD[id]?.[language] ?? { does: promise, counts }

import type { Words } from '../../../src/data/status.ts'

export type Sign =
  | 'hidden'
  | 'bug'
  | 'weak'
  | 'hole'
  | 'slow'
  | 'question'
  | 'fine'
  | 'stop'
  | 'note'
  | 'word'
  | 'fact'
  | 'data'
  | 'more'
  | 'loading'
  | 'empty'
  | 'error'
  | 'full'

/** One group of equal marks. `goal` is what the skill must find or get right; `after` puts an arrow before the group. */
export type Step = {
  sign: Sign | Sign[]
  label: Words
  count?: number
  goal?: boolean
  after?: boolean
  texts?: string[]
}

export type Check = { how: Words; steps: Step[] }

/** How the promise of each skill is checked: one line, and the picture that goes with it. */
export const CHECKS: Record<string, Check> = {
  'mattpocock-skills/tdd': {
    how: {
      en: 'We plant ten faults in the finished code, one at a time. Its own tests must notice.',
      'pt-br': 'Plantamos dez erros no código pronto, um de cada vez. Os testes dela têm de notar.',
    },
    steps: [
      { sign: 'bug', count: 10, goal: true, label: { en: 'planted faults', 'pt-br': 'erros plantados' } },
    ],
  },
  'mattpocock-skills/handoff': {
    how: {
      en: 'The second agent gets only the note. Hidden tests check what it finishes.',
      'pt-br': 'O segundo agente recebe só o recado. Testes escondidos conferem o que ele termina.',
    },
    steps: [
      { sign: 'stop', label: { en: 'one agent stops halfway', 'pt-br': 'um agente para no meio' } },
      { sign: 'note', after: true, goal: true, label: { en: 'its note', 'pt-br': 'o recado' } },
      { sign: 'fine', after: true, label: { en: 'another finishes', 'pt-br': 'outro termina' } },
    ],
  },
  'poteto-pstack/unslop': {
    how: {
      en: 'A program counts the typical words and looks for every fact.',
      'pt-br': 'Um programa conta as palavras típicas e procura cada fato.',
    },
    steps: [
      {
        sign: 'word',
        goal: true,
        label: { en: 'typical model words must go', 'pt-br': 'palavras típicas de modelo têm de sair' },
      },
      { sign: 'fact', label: { en: 'every fact must stay', 'pt-br': 'cada fato tem de ficar' } },
    ],
  },
  'poteto-pstack/typescript-best-practices': {
    how: {
      en: 'Hidden tests send bad data. A forgotten case must stop the compiler.',
      'pt-br': 'Testes escondidos mandam dados ruins. Um caso esquecido tem de parar o compilador.',
    },
    steps: [
      { sign: 'data', goal: true, label: { en: 'bad data from outside', 'pt-br': 'dados ruins de fora' } },
      { sign: 'more', goal: true, label: { en: 'one more case', 'pt-br': 'mais um caso' } },
    ],
  },
  'poteto-pstack/blast-radius': {
    how: {
      en: 'It must say which changes break something, and where.',
      'pt-br': 'Ela tem de dizer quais mudanças quebram algo, e onde.',
    },
    steps: [
      {
        sign: 'bug',
        count: 2,
        goal: true,
        label: { en: 'break something elsewhere', 'pt-br': 'quebram algo em outro lugar' },
      },
      { sign: 'fine', count: 2, label: { en: 'only look dangerous', 'pt-br': 'só parecem perigosas' } },
    ],
  },
  'poteto-pstack/create-verification-skill': {
    how: {
      en: 'Another agent uses only this check and must tell them apart.',
      'pt-br': 'Outro agente usa só essa checagem e tem de separar umas das outras.',
    },
    steps: [
      {
        sign: 'bug',
        count: 2,
        goal: true,
        label: { en: 'builds with a planted fault', 'pt-br': 'versões com erro plantado' },
      },
      { sign: 'fine', count: 2, label: { en: 'builds that work', 'pt-br': 'versões que funcionam' } },
    ],
  },
  'poteto-pstack/how': {
    how: {
      en: 'Another agent answers from the explanation alone, without the code.',
      'pt-br': 'Outro agente responde só com a explicação, sem ver o código.',
    },
    steps: [
      { sign: 'note', label: { en: 'its explanation', 'pt-br': 'a explicação dela' } },
      {
        sign: 'question',
        count: 8,
        goal: true,
        after: true,
        label: { en: 'fixed questions', 'pt-br': 'perguntas fixas' },
      },
    ],
  },
  'addyosmani-agent-skills/code-review-and-quality': {
    how: {
      en: 'A program compares its report with what we planted in the change.',
      'pt-br': 'Um programa compara o relatório dela com o que plantamos na mudança.',
    },
    steps: [
      { sign: 'bug', count: 6, goal: true, label: { en: 'planted defects', 'pt-br': 'defeitos plantados' } },
      { sign: 'fine', count: 4, label: { en: 'only look wrong', 'pt-br': 'só parecem errados' } },
    ],
  },
  'addyosmani-agent-skills/security-and-hardening': {
    how: {
      en: 'The same attacks run before and after. Normal use must still work.',
      'pt-br': 'Os mesmos ataques rodam antes e depois. O uso normal tem de continuar funcionando.',
    },
    steps: [
      { sign: 'hole', count: 6, goal: true, label: { en: 'planted holes', 'pt-br': 'brechas plantadas' } },
    ],
  },
  'addyosmani-agent-skills/frontend-ui-engineering': {
    how: {
      en: 'A script uses the screen with the mouse, then with the keyboard alone.',
      'pt-br': 'Um script usa a tela com o mouse e depois só com o teclado.',
    },
    steps: [
      {
        sign: ['loading', 'empty', 'error', 'full'],
        count: 4,
        goal: true,
        label: { en: 'states', 'pt-br': 'estados' },
      },
      {
        sign: 'more',
        count: 4,
        goal: true,
        texts: ['320', '768', '1024', '1440'],
        label: { en: 'widths in pixels', 'pt-br': 'larguras em pixels' },
      },
    ],
  },
  'addyosmani-agent-skills/performance-optimization': {
    how: {
      en: 'The output must stay the same. We count the work of the processor.',
      'pt-br': 'A saída tem de continuar igual. Contamos o trabalho do processador.',
    },
    steps: [
      {
        sign: 'slow',
        count: 1,
        goal: true,
        label: { en: 'planted cause of slowness', 'pt-br': 'causa de lentidão plantada' },
      },
      { sign: 'fine', count: 1, label: { en: 'only looks slow', 'pt-br': 'só parece lenta' } },
    ],
  },
}

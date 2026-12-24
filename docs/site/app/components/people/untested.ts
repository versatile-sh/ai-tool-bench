import type { Words } from '../../../src/data/status.ts'

const ANSWERS: Words = {
  en: 'It asks until the plan is clear. Only the answers show if the questions are good, and a program that answers would have to understand each one. We would test two models at once.',
  'pt-br':
    'Ela pergunta até o plano ficar claro. Só as respostas mostram se as perguntas são boas, e um programa que responde teria que entender cada uma. Seriam dois modelos testados de uma vez.',
}

/** The skills for which we know no fair test, and why. Their pages promise none. */
export const NO_FAIR_TEST: Record<string, Words> = {
  'mattpocock-skills/grill-me': ANSWERS,
  'mattpocock-skills/grill-with-docs': ANSWERS,
  'mattpocock-skills/improve-codebase-architecture': {
    en: 'It proposes which parts of a program should become one. If that is wrong, no test fails and nothing gets slower. We could only measure if it shares our taste.',
    'pt-br':
      'Ela propõe quais partes de um programa deviam virar uma só. Se estiver errada, nenhum teste falha e nada fica mais lento. Só daria para medir se ela tem o mesmo gosto que nós.',
  },
  'addyosmani-agent-skills/spec-driven-development': {
    en: 'It writes down what to build and waits until a person agrees. Its worth is in what that person corrects, and no program can say if such a text is right.',
    'pt-br':
      'Ela escreve o que vai ser feito e espera alguém concordar. O valor está no que essa pessoa corrige, e nenhum programa sabe dizer se um texto desses está certo.',
  },
}

export const NO_FAIR_TEST_KNOWN: Words = {
  en: 'No fair test known',
  'pt-br': 'Sem teste justo conhecido',
}

import type { Words } from '../../../src/data/status.ts'
import type { Drawing } from '../../figures/drawing.tsx'
import { PROGRAM } from '../../../src/data/program.ts'

/** How our program works for somebody who never heard of it: three steps, each with its drawing. */
export const STEPS: (Words & { drawing: Drawing })[] = [
  {
    drawing: 'terminal-window',
    en: 'You use Claude as always.',
    'pt-br': 'Nada muda no jeito de usar o Claude.',
  },
  {
    drawing: 'eye',
    en: `${PROGRAM} looks at each command and at each text that you paste.`,
    'pt-br': `O ${PROGRAM} olha cada comando e cada texto colado.`,
  },
  {
    drawing: 'seal-check',
    en: 'It calls a tool by itself only where our tests proved that it saves money and the work stays right. Everything else stays untouched.',
    'pt-br':
      'Ele só chama uma ferramenta por conta própria onde nossos testes provaram que ela economiza dinheiro e o trabalho continua certo. O resto fica como está.',
  },
]

/** The question of one who would rather install the tools alone. */
export const WHY: Words = {
  en: 'Why not install the tools yourself?',
  'pt-br': 'Por que não instalar as ferramentas por conta própria?',
}

/** Its answer. */
export const BECAUSE: Words = {
  en: `A tool can save in one place and cost more in another. ${PROGRAM} keeps only the places where it wins, and changes them when a new test says so.`,
  'pt-br': `Uma ferramenta pode economizar num lugar e custar mais em outro. O ${PROGRAM} fica só com os lugares em que ela ganha, e troca quando um teste novo manda.`,
}

/** The one button that leads to it. */
export const USE: Words = { en: `Use ${PROGRAM}`, 'pt-br': `Usar o ${PROGRAM}` }

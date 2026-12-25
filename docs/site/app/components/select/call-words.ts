import { PROGRAM } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'

/** What the button of every call says. */
export const USE: Words = { en: `Use ${PROGRAM}`, 'pt-br': `Usar o ${PROGRAM}` }

/** What it does with every tool: the sentence for a page that is about no single one. */
export const EVERY: Words = {
  en: `${PROGRAM} calls each tool only where it wins.`,
  'pt-br': `O ${PROGRAM} só chama cada ferramenta onde ela ganha.`,
}

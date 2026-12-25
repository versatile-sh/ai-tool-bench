import type { Words } from './data/status.ts'

/** A tool whose first test is on its way, under the name that its result will have. */
export type Next = {
  name: string
  version: string
  licence: string
  url: string
  does: Words
  /** What the first test asks; absent before its plan stands. */
  asks?: Words
  /** The day of its result, such as 2026-12-25; absent as long as nobody can say it. */
  day?: string
}

/** The one list of what is being tested now. It counts for nothing, and an entry with a result is shown no more. */
export const NEXT: { tools: Next[]; skills: string[] } = {
  tools: [
    {
      name: 'ai-memory',
      version: '3.8.1',
      licence: 'MIT',
      url: 'https://github.com/akitaonrails/ai-memory',
      does: { en: 'Remembers earlier sessions.', 'pt-br': 'Lembra das sessões anteriores.' },
      asks: {
        en: 'Is the second session cheaper and right?',
        'pt-br': 'A segunda sessão sai mais barata e certa?',
      },
      day: '2026-12-25',
    },
    {
      name: 'Serena',
      version: '2.1.0',
      licence: 'GPL-3.0-or-later',
      url: 'https://github.com/oraios/serena',
      does: {
        en: 'Asks the language server of each language where something is and who uses it. It can change a whole function at once.',
        'pt-br':
          'Usa o servidor de cada linguagem para dizer onde algo está e quem usa. Troca uma função inteira de uma vez.',
      },
      asks: {
        en: 'Does Claude answer cheaper when it asks a language server instead of searching?',
        'pt-br':
          'O Claude responde mais barato quando pergunta a um servidor de linguagem em vez de procurar?',
      },
    },
    {
      name: 'tokensave',
      version: '7.19.1',
      licence: 'MIT',
      url: 'https://github.com/tokensave-dev/tokensave-cli',
      does: {
        en: 'Keeps an index of the project and answers what calls what, so that Claude need not search file by file.',
        'pt-br':
          'Guarda um índice do projeto e responde o que chama o quê, para o Claude não precisar procurar arquivo por arquivo.',
      },
      asks: {
        en: 'Does Claude answer cheaper when it asks a ready index of the code instead of searching?',
        'pt-br':
          'O Claude responde mais barato quando pergunta a um índice pronto do código em vez de procurar?',
      },
    },
  ],
  skills: ['security-and-hardening', 'code-review-and-quality', 'blast-radius'],
}

/** What stands over the list, and the state of everything in it. */
export const NOW: Words = { en: 'Being tested now', 'pt-br': 'Em teste agora' }
export const IN_TEST: Words = { en: 'in test', 'pt-br': 'em teste' }
export const NO_RESULT: Words = { en: 'no result yet', 'pt-br': 'ainda sem resultado' }

/** A moment as its day, such as 2026-12-25. */
export const dayOf = (now = Date.now()): string => new Date(now).toISOString().slice(0, 10)

/** When a result comes. A day that nobody said or that is over is no promise, so then only that there is none yet. */
export function dueOn(day: string | undefined, now = Date.now()): Words {
  if (!day || dayOf(now) > day) return NO_RESULT
  const date = new Date(day)
  const [long, short] = [
    date.toLocaleDateString('en-GB', { day: 'numeric', month: 'long', timeZone: 'UTC' }),
    date.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit', timeZone: 'UTC' }),
  ]
  return { en: `result on ${long}`, 'pt-br': `resultado em ${short}` }
}

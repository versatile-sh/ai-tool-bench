import type { Words } from '../../../src/data/status.ts'

/** What Claude Code can no longer do with four tools, from the list in the plan of the recording. */
export const GONE: Words[] = [
  { en: 'Helper agents and workflows', 'pt-br': 'Agentes ajudantes e fluxos de trabalho' },
  { en: 'Web search and web pages', 'pt-br': 'Busca na web e páginas da web' },
  { en: 'Watching a log line by line', 'pt-br': 'Acompanhar um log linha a linha' },
  {
    en: 'Skills that Claude takes by itself; one that you type still works',
    'pt-br': 'Skills que o Claude pega sozinho; as que você digita ainda funcionam',
  },
  {
    en: 'With many MCP servers it can even cost more',
    'pt-br': 'Com muitos servidores MCP, pode até custar mais',
  },
]

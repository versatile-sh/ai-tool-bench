import { Phosphor, type Drawing } from './phosphor.tsx'

/** Each tool: its name as its own project writes it, and one drawing for what it does. */
const TOOLS: Record<string, [name: string, drawing: Drawing]> = {
  rtk: ['RTK', 'scissors'],
  caveman: ['Caveman', 'chat-dots'],
  ponytail: ['Ponytail', 'feather'],
  comby: ['comby', 'swap'],
  codemod: ['Codemod', 'wrench'],
  esbuild: ['esbuild', 'arrows-in-line-horizontal'],
  'ast-grep': ['ast-grep', 'magnifying-glass'],
  yek: ['yek', 'stack'],
  difftastic: ['difftastic', 'git-diff'],
  'html-to-markdown': ['html-to-markdown', 'markdown-logo'],
  toon: ['TOON', 'brackets-curly'],
  graphify: ['Graphify', 'graph'],
  serena: ['Serena', 'magnifying-glass'],
  tokensave: ['tokensave', 'list-checks'],
}

/** The name of a tool as its own project writes it; a tool without an entry keeps its id. */
export const toolName = (id: string): string => TOOLS[id]?.[0] ?? id

/** The drawing of a tool; a tool without an entry gets a wrench. */
export const ToolMark = ({ tool }: { tool: string }) => <Phosphor name={TOOLS[tool]?.[1] ?? 'wrench'} />

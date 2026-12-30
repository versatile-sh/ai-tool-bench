import { PROGRAM, PROGRAM_ID } from '../../src/data/program.ts'
import { ToolMark } from '../figures/tools.tsx'
type Translate = (en: string, pt: string) => string

const paths = {
  toon: 'M8 3H5v6l-3 3 3 3v6h3M16 3h3v6l3 3-3 3v6h-3M10 9h4m-4 6h4',
  'html-to-markdown': 'M3 5h18v14H3zM6 15V9l3 4 3-4v6m5-6v6m-2-2 2 2 2-2',
  yek: 'M2 6h8l2 2h10v12H2zM2 10h20m-15 4h10m-10 3h7',
  difftastic: 'M4 4h6v16H4zM14 4h6v16h-6zM6 9h2m8 5h2m-1-1v2',
  'ast-grep': 'M3 3h6v5H3zM6 8v10h5M6 12h5M13 14a5 5 0 1 0 0-10 5 5 0 1 0 0 10m4-1 5 6',
  esbuild: 'M13 2 4 14h7l-1 8 10-13h-8z',
  comby: 'M4 7h11l-3-3m3 3-3 3M20 17H9l3-3m-3 3 3 3',
  codemod: 'M8 6 3 12l5 6M16 6l5 6-5 6M14 4l-4 16',
  rtk: 'M4 5l7 7-7 7M13 19h7',
  caveman: 'M5 4h14a2 2 0 012 2v10a2 2 0 01-2 2h-8l-6 4v-4a2 2 0 01-2-2V6a2 2 0 012-2ZM8 9h8M8 13h5',
  ponytail: 'M7 7l-5 5 5 5m10-10 5 5-5 5M14 4l-4 16',
  generic: 'M3 7l9-5 9 5-9 5zM3 12l9 5 9-5M3 17l9 5 9-5',
  arrow: 'M4 12h16m-6-6 6 6-6 6',
  file: 'M14 2H5v20h14V7zM14 2v6h5M9 12h6m-6 4h6',
  out: 'M6 18 18 6M7 6h11v11',
  down: 'm6 9 6 6 6-6',
  next: 'm9 6 6 6-6 6',
  back: 'm15 6-6 6 6 6',
}

/** Line icons used beside labels. */
export function Icon({ name }: { name: keyof typeof paths }) {
  return (
    <svg
      className="glyph"
      aria-hidden="true"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={paths[name]} />
    </svg>
  )
}

/** Consistent visual identifier for each tool. */
export function ToolIcon({ tool }: { tool: string }) {
  return (
    <span className="tool-icon" data-tool={tool}>
      <ToolMark tool={tool} />
    </span>
  )
}

/** Use the spelling published by the project. */
export function displayTool(id: string) {
  return id
    .replace(/\btoon\b/g, 'TOON')
    .replace(/\bgraphify\b/g, 'Graphify')
    .replace(/\bserena\b/g, 'Serena')
    .replace(/\bsmall-start\b/g, 'Small start')
    .replaceAll(PROGRAM_ID, PROGRAM)
}

/** Turn machine identifiers into familiar names. */
export function modelName(id: string, t: Translate) {
  return id
    .replace(
      /claude-(\w+)-(\d+)-(\d+)(?:-\d{8})?/gi,
      (_, name: string, a: string, b: string) =>
        'Claude ' + name.charAt(0).toUpperCase() + name.slice(1) + ' ' + a + '.' + b,
    )
    .replaceAll('gpt-', 'GPT-')
    .replaceAll('default effort', t('default effort', 'esforço padrão'))
    .replaceAll(' and ', t(' and ', ' e '))
}

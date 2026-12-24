const OTHER = 'M3 7l9-5 9 5-9 5zM3 12l9 5 9-5M3 17l9 5 9-5'

const paths: Record<string, string> = {
  rtk: 'M4 5l7 7-7 7M13 19h7',
  caveman: 'M5 4h14a2 2 0 012 2v10a2 2 0 01-2 2h-8l-6 4v-4a2 2 0 01-2-2V6a2 2 0 012-2ZM8 9h8M8 13h5',
  ponytail: 'M7 7l-5 5 5 5m10-10 5 5-5 5M14 4l-4 16',
  toon: 'M4 6h16M4 12h7M4 18h12M15 12h5',
  'html-to-markdown': 'M3 18V6l5 6 5-6v12M19 6v11m-3-3 3 3 3-3',
  yek: 'M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9',
  difftastic: 'M12 3v18M3 8h5M5.5 5.5v5M16 8h5M3 16h5M16 16h5',
  'ast-grep': 'M12 5v5M5 19v-4h14v4M12 10v5M9 5h6M3 19h4M17 19h4',
  esbuild: 'M5 6l6 6-6 6M13 6l6 6-6 6',
  vxc: 'M4 12l5 6L20 6',
  agent: 'M5 8h14v11H5zM12 8V4M9 13v2M15 13v2',
  arrow: 'M4 12h16m-6-6 6 6-6 6',
}

/** A line icon by the name of the tool or of the action it stands for. */
export function Glyph({ name }: { name: string }) {
  return (
    <svg
      className="h-glyph"
      viewBox="0 0 24 24"
      aria-hidden="true"
      focusable="false"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d={paths[name] ?? OTHER} />
    </svg>
  )
}

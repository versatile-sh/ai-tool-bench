import type { ReactNode } from 'react'
import { SmallGauge } from '../gauge.tsx'

/** A sheet of paper with its lines; `marked` is the sheet that a tool has worked on. */
function Sheet({ x, lines, marked }: { x: number; lines: number[]; marked?: boolean }) {
  return (
    <g transform={`translate(${x} 0)`}>
      <rect className="draw-sheet" x="2" y="6" width="50" height="64" rx="8" />
      {lines.map((width, index) => (
        <path
          key={index}
          className={marked ? 'draw-new' : 'draw-old'}
          d={`M12 ${19 + index * 9.5}h${width}`}
        />
      ))}
    </g>
  )
}

function Drawn({ children }: { children: ReactNode }) {
  return (
    <svg className="draw" viewBox="0 0 140 76" aria-hidden="true" focusable="false">
      {children}
    </svg>
  )
}

/** The same work without and with the tool: two sheets, the second one shorter. */
export function Twice() {
  return (
    <Drawn>
      <Sheet x={8} lines={[30, 22, 30, 16, 26]} />
      <path className="draw-quiet" d="M66 34h8M66 42h8" />
      <Sheet x={78} lines={[30, 18, 24]} marked />
    </Drawn>
  )
}

/** Every text and number kept: a pile of sheets, the first one readable. */
export function Kept() {
  return (
    <Drawn>
      <rect className="draw-sheet draw-far" x="62" y="4" width="50" height="58" rx="8" />
      <rect className="draw-sheet draw-near" x="51" y="8" width="50" height="60" rx="8" />
      <Sheet x={34} lines={[30, 24, 30, 18, 26]} marked />
    </Drawn>
  )
}

/** Counted and judged: the needle has left the middle. */
export function Judged() {
  return <SmallGauge at={124} />
}

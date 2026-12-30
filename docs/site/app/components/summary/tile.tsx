import { Phosphor } from '../../figures/drawing.tsx'
import { ToolIcon } from '../bench.tsx'
import type { Role } from './ways.ts'

/** What stands on the tile of a way of ours: a written line, a switch that is off. */
const DRAWN: Record<Exclude<Role, 'tool' | 'nothing'>, string> = {
  simpler: 'M5 8h14M5 12h14M5 16h8',
  idle: 'M9 8v8M15 8v8',
}

/** The sign of one way: the drawing of the tool itself, or a quiet one of ours. */
export function Tile({ role, tool }: { role: Role; tool: string }) {
  if (role === 'tool') return <ToolIcon tool={tool} />
  return (
    <span className="y-tile" data-role={role} aria-hidden="true">
      {role === 'nothing' ? (
        <Phosphor name="prohibit" />
      ) : (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
          <path d={DRAWN[role]} />
        </svg>
      )}
    </span>
  )
}

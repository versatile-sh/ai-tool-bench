import { displayTool, ToolIcon } from '../bench.tsx'
import { OursMark } from '../ours-mark.tsx'
import { capital } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { CallRow } from './data.server.ts'
import { Coded } from './line.tsx'
import { NEXT } from './words.ts'
import './parts.css'

/** The sign of a tool, or a quiet one for a way without any. */
const Sign = ({ tool }: Pick<CallRow, 'tool'>) =>
  tool ? <ToolIcon tool={tool} /> : <i className="sel-plain" aria-hidden="true" />

/** Where a call goes: a tool with its icon, or a shorter way of typing the same command. */
export function Goes({ to, tool }: Pick<CallRow, 'to' | 'tool'>) {
  const { language } = useLanguage()
  const name = to[language]
  return (
    <span className="sel-goes">
      <Sign tool={tool} />
      <span>{tool || name.includes(', ') ? <b>{name}</b> : <code>{name}</code>}</span>
    </span>
  )
}

/** The name of a call with its icon, its commands as code and a small word where we made it or where only the next version has it; a tool keeps its own first letter. */
export function Named({ name, tool, ours, next }: Pick<CallRow, 'name' | 'tool' | 'ours' | 'next'>) {
  const { language } = useLanguage()
  const said = name[language]
  const own = tool !== undefined && said.startsWith(displayTool(tool))
  return (
    <span className="sel-goes">
      <Sign tool={tool} />
      <span>
        <b>
          <Coded>{own ? said : capital(said)}</Coded>
        </b>
        {ours && <OursMark />}
        {next && <small className="sel-next"> {NEXT[language]}</small>}
      </span>
    </span>
  )
}

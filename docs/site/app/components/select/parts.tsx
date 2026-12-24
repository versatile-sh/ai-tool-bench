import { ToolIcon } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { CallRow } from './data.server.ts'
import './parts.css'

/** Where a call goes: a tool with its icon, or a shorter way of typing the same command. */
export function Goes({ to, tool, setting }: Pick<CallRow, 'to' | 'tool' | 'setting'>) {
  const { language } = useLanguage()
  const name = to[language]
  return (
    <span className="sel-goes">
      {tool ? <ToolIcon tool={tool} /> : <i className="sel-plain" aria-hidden="true" />}
      <span>
        {tool || name.includes(', ') ? <b>{name}</b> : <code>{name}</code>}
        {setting && <small> {setting[language]}</small>}
      </span>
    </span>
  )
}

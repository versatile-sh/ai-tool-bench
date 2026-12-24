import { Words } from '../../kit/index.tsx'
import { displayTool, ToolIcon } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Brief, CallRow } from './data.server.ts'
import './parts.css'

/** Every tool that our own tool can call; where some are `lit`, the others step back. */
export function Tools({ tools, lit = tools }: { tools: string[]; lit?: string[] }) {
  const { t } = useLanguage()
  return (
    <ul
      className="sel-tools"
      aria-label={t('The tools that it can call', 'As ferramentas que ele pode chamar')}
    >
      {tools.map((tool) => (
        <li key={tool} title={displayTool(tool)} data-lit={lit.includes(tool) || undefined}>
          <ToolIcon tool={tool} />
          <span className="p-hidden">{displayTool(tool)}</span>
        </li>
      ))}
    </ul>
  )
}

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

/** The number of a call and what it is of; only the number carries the colour. */
export function Change({ brief: { number, of, tone } }: { brief: Brief }) {
  const { language } = useLanguage()
  return (
    <span className="sel-change">
      {tone ? <Words is={tone}>{number[language]}</Words> : <b>{number[language]}</b>} {of[language]}
    </span>
  )
}

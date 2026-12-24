import type { ReactNode } from 'react'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { Button } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { callOf, EVERY, USE } from './call-words.ts'
import type { OfTool } from './data.server.ts'
import { Coded, lineOf } from './line.tsx'
import './call.css'

function Call({ sentence, children }: { sentence: string; children?: ReactNode }) {
  const { language, path } = useLanguage()
  return (
    <aside className="call k-card">
      <p className="call-says">
        <Coded>{sentence}</Coded>
      </p>
      {children && <p className="call-more">{children}</p>}
      <Button primary icon="program" to={path(PROGRAM_PAGE)}>
        {USE[language]}
      </Button>
    </aside>
  )
}

/** The way to our own program from a page that is about no single tool; `children` is one more line of that page. */
export function ProgramCall({ children }: { children?: ReactNode }) {
  const { language } = useLanguage()
  return <Call sentence={EVERY[language]}>{children}</Call>
}

/**
 * The way to our own program from the page of one tool: what it does with this tool today, from the list of its
 * decisions, and the button to it. `whole` adds every command and every reason. Before the benchmark has chosen
 * there is nothing to say.
 */
export function ToolCall({ of, whole }: { of: OfTool | undefined; whole?: boolean }) {
  const { t, language } = useLanguage()
  if (!of) return null
  return (
    <Call sentence={callOf(of).sentence[language]}>
      {whole && (
        <Coded>{`${PROGRAM}${t(', our own program, ', ', o nosso programa, ')}${lineOf(language, of)}`}</Coded>
      )}
    </Call>
  )
}

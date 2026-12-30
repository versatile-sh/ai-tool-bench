import { ProgramMark } from '../../figures/program-mark.tsx'
import type { ReactNode } from 'react'
import { PROGRAM_PAGE } from '../../../src/data/program.ts'
import { Button } from '../../kit/button.tsx'
import { Fold } from '../../figures/fold.tsx'
import { useLanguage } from '../use-language.ts'
import { EVERY, USE } from './call-words.ts'
import { SWITCH, USE_VXC, VXC_INSTALL, VXC_SITE } from '../vxc/words.ts'
import { Coded } from './line.tsx'
import type { ToolWords } from './tool-call.server.ts'
import './call.css'

function Call({ sentence, children }: { sentence: string; children?: ReactNode }) {
  const { language, path } = useLanguage()
  return (
    <aside className="call k-card">
      <p className="call-says">
        <Coded>{sentence}</Coded>
      </p>
      <Button main href={path(PROGRAM_PAGE)}>
        <ProgramMark />
        {USE[language]}
      </Button>
      {children}
    </aside>
  )
}

/** The way to vxc from the page that compares it: a linter has nothing to do with our program for AI tools. */
export function VxcCall() {
  const { language } = useLanguage()
  return (
    <aside className="call k-card">
      <p className="call-says">{SWITCH[language]}</p>
      <code className="call-line">{VXC_INSTALL}</code>
      <Button main href={VXC_SITE}>
        {USE_VXC[language]}
      </Button>
    </aside>
  )
}

/** The way to our own program from a page that is about no single tool; `children` is one more line of that page. */
export function ProgramCall({ children }: { children?: ReactNode }) {
  const { language } = useLanguage()
  return <Call sentence={EVERY[language]}>{children && <p className="call-more">{children}</p>}</Call>
}

/**
 * The way to our own program from the page of one tool: what it does with this tool today, the button to it, and
 * behind a click why. Before the benchmark has chosen there is nothing to say.
 */
export function ToolCall({ of }: { of: ToolWords | undefined }) {
  const { t, language } = useLanguage()
  if (!of) return null
  return (
    <Call sentence={of.title[language]}>
      {of.why && (
        <Fold title={t('Why', 'Por quê')}>
          <p>
            <Coded>{of.why[language]}</Coded>
          </p>
        </Fold>
      )}
    </Call>
  )
}

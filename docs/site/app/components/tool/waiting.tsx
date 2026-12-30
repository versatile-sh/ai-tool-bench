import { State } from '../../figures/state.tsx'
import { noResult } from '../results/words.ts'
import { useLanguage } from '../use-language.ts'
import type { ToolHead } from './data.server.ts'

/** The one page of a tool that waits for its first result: what we will do, in one sentence. */
export function Waiting({ head }: { head: ToolHead }) {
  const words = useLanguage()
  const { t } = words
  return (
    <div className="t-summary">
      <p className="s-verdict">
        <State is="none">{noResult(words)}</State>:{' '}
        {t(
          `we will give Claude the same jobs with and without ${head.name}, and show the measures here.`,
          `vamos dar ao Claude as mesmas tarefas com e sem ${head.name}, e mostrar as medidas aqui.`,
        )}
      </p>
    </div>
  )
}

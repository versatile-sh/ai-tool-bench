import type { ReactNode } from 'react'
import { Fold } from '../../figures/fold.tsx'
import { useLanguage } from '../use-language.ts'
import { Counted, Question, Verdict } from './answer.tsx'
import type { Score } from './data.server.ts'
import { PromiseList } from './promises.tsx'
import { ProofList } from './proofs.tsx'
import { StageBars } from './stages.tsx'
import { Table } from './table.tsx'
import { WentWrong } from './wrong.tsx'

/** A test answered in the same order everywhere: the verdict, then every example; the rest opens on demand. */
export function TestAnswer({
  score,
  tool,
  name,
  why,
  order,
  also,
}: {
  score: Score
  tool: string
  name: string
  why?: ReactNode
  /** The address word that holds the order of a second list on one page. */
  order?: string
  /** What stands between the answer and the examples. */
  also?: ReactNode
}) {
  const { t, language } = useLanguage()
  const { card, proofs, promises } = score
  return (
    <div className="s-answer" data-tool={tool}>
      <Verdict score={score} />
      {promises && <PromiseList promises={promises} name={name} kept={score.task?.kept[language] ?? ''} />}
      {(score.wrong || score.worst) && <WentWrong wrong={score.wrong} worst={score.worst} name={name} />}
      {also}
      {proofs.length > 0 && <ProofList score={score} name={name} order={order} />}
      <div className="s-all">
        <Fold
          title={t('All measures', 'Todas as medidas')}
          note={t('what we asked and how we counted', 'o que pedimos e como contamos')}
          open={proofs.length === 0 || undefined}
        >
          <Question score={score} />
          <Table score={score} name={name} />
          {card.stages && <StageBars sides={card.stages} name={name} besideWork={card.besideWork} />}
          {!score.unused && <Counted score={score} why={why} />}
        </Fold>
      </div>
    </div>
  )
}

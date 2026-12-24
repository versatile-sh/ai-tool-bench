import type { ProjectLoss } from '../../../src/data/model.ts'
import { saidAlready, type Wrong } from '../../../src/data/wrong.ts'
import { int } from '../../../src/format.ts'
import { JOBS } from '../../../src/i18n/asked.ts'
import { useLanguage } from '../use-language.ts'

type Counted = { passed?: number; total?: number }

/** What goes wrong, in sight under the verdict: the worst job, and the project that lost the most. */
export function WentWrong({ wrong, worst, name }: { wrong?: Wrong; worst?: ProjectLoss; name: string }) {
  const { t, language } = useLanguage()
  const times = ({ passed = 0, total = 0 }: Counted) =>
    `${int(language, passed)} ${t('of', 'de')} ${int(language, total)}`
  const project = worst && !(wrong && saidAlready(wrong, worst)) && (
    <span className="s-project">
      {t('Worst project: ', 'Projeto que mais perdeu: ')}
      {worst.name}, {times(worst.reference)} {t('right without, ', 'certas sem, ')}
      <em>{times(worst.candidate)}</em>
      {t(' with.', ' com.')}
    </span>
  )
  if (!wrong) return project ? <p className="s-wrong">{project}</p> : null
  const { jobs, without, own, unread, why } = wrong
  const asks = wrong.asks === undefined ? undefined : JOBS[wrong.asks]?.[language]
  const job = asks ? `${asks} · ${wrong.job}` : wrong.job
  return (
    <p className="s-wrong">
      <b>
        {jobs === 1
          ? t(`One job went wrong: ${job}.`, `Uma tarefa deu errado: ${job}.`)
          : t(
              `${int(language, jobs)} jobs did worse. The worst: ${job}.`,
              `${int(language, jobs)} tarefas saíram piores. A pior: ${job}.`,
            )}
      </b>{' '}
      {t('With', 'Com')} {name}
      {t(' it was right in ', ' acertou em ')}
      <em>{times(own)}</em>
      {t(' sessions, without in ', ' vezes, sem em ')}
      {times(without)}.{' '}
      {why
        ? why[language]
        : unread !== undefined &&
          t(
            `In ${int(language, unread)}, what Claude read no longer held the answer.`,
            `Em ${int(language, unread)}, o que o Claude leu já não trazia a resposta.`,
          )}
      {project}
    </p>
  )
}

import { decimal, int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import type { Cents, Whole } from './data.server.ts'
import { Coded } from '../select/line.tsx'
import { KINDS, ONLY_START, WAS_ON } from './words.ts'
import './whole.css'

/** Fewer cents than this are written as 0.0, without a sign. */
const NOTHING = 0.05

/** For how large a job the number holds, and where the saving comes from; it stands in the size of the number. */
export function WholeSize({ of: { money } }: { of: Whole }) {
  const { t, language } = useLanguage()
  if (!money) return null
  const { all, start } = money
  const whole = (cents: number) => int(language, Math.round(cents))
  const [each, saved, part] = [whole(all.without), whole(all.saved), whole(start?.saved ?? 0)]
  return (
    <>
      {t(`On short jobs of about ${each} cents.`, `Em tarefas curtas, de uns ${each} centavos de dólar.`)}
      {start &&
        ` ${t(
          `Our estimate: about ${part} of the ${saved} cents saved come from the smaller start, so a long session saves a smaller share.`,
          `Nossa estimativa: uns ${part} dos ${saved} centavos economizados vêm do início menor, então uma sessão longa economiza uma parte menor.`,
        )}`}
    </>
  )
}

/** The saving in cents by kind of job, with what the estimate rests on. */
export function WholeMoney({ of: { id, money, moneySoon } }: { of: Whole }) {
  const { t, language } = useLanguage()
  if (!money || money.kinds.length === 0) return null
  const cents = (value: number) => decimal(language, Math.abs(value) < NOTHING ? 0 : value)
  const cells = ({ without, own, saved }: Cents) => (
    <>
      <td>{cents(without)}</td>
      <td>{cents(own)}</td>
      <td>{cents(saved)}</td>
    </>
  )
  return (
    <div className="whole-money">
      <table>
        <caption>{t('Cents for one job, on average', 'Centavos de dólar por tarefa, em média')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('Job', 'Tarefa')}</th>
            <th scope="col">{t('Without', 'Sem')}</th>
            <th scope="col">{t('With', 'Com')}</th>
            <th scope="col">{t('Saved', 'Economia')}</th>
          </tr>
        </thead>
        <tbody>
          {money.kinds.map((row) => (
            <tr key={row.kind}>
              <th scope="row">
                {KINDS[row.kind]?.[language] ?? row.kind}
                {row.kind === money.start?.kind && ONLY_START[language]}
              </th>
              {cells(row)}
            </tr>
          ))}
          <tr>
            <th scope="row">{t('All together', 'Todas juntas')}</th>
            {cells(money.all)}
          </tr>
        </tbody>
      </table>
      <p>
        <Coded>{WAS_ON[id][language]}</Coded>
      </p>
      {money.start && (
        <p>
          {t(
            'We did not measure the parts apart. The estimate takes the jobs in which only the smaller start is at work, and counts the same cents in every other job.',
            'Não medimos as partes separadas. A estimativa usa as tarefas em que só o início menor age, e conta os mesmos centavos em todas as outras.',
          )}
          {moneySoon?.start &&
            ` ${t(
              `Less than an hour after another session a job saves ${cents(moneySoon.all.saved)} cents, ${cents(moneySoon.start.saved)} of them from the start.`,
              `Menos de uma hora depois de outra sessão, uma tarefa economiza ${cents(moneySoon.all.saved)} centavos, ${cents(moneySoon.start.saved)} deles do início.`,
            )}`}
        </p>
      )}
    </div>
  )
}

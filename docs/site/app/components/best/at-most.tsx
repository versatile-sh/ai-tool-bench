import { Fragment } from 'react'
import { Fold, Part, whenSeen } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import type { Limit } from './data.server.ts'
import { PriceBar } from './price-bar.tsx'
import { atMost, ofPrice } from './words.ts'

const PARTS = ['read', 'most'] as const

/** The price of a job as the whole bar, with what Claude reads and what can be saved of it. */
const Shares = ({ row }: { row: Limit['rows'][number] }) => (
  <span className="best-shares">
    {PARTS.map((part) => (
      <i
        key={part}
        className="k-grow"
        data-part={part}
        ref={whenSeen}
        style={vars({ '--share': `${row[part]}%` })}
      />
    ))}
  </span>
)

/** A sentence in which backticks stand around what one types. */
const Coded = ({ text }: { text: string }) =>
  text
    .split('`')
    .map((part, index) => <Fragment key={index}>{index % 2 === 1 ? <code>{part}</code> : part}</Fragment>)

/** What each recording says, and why it is so little: what Claude reads of the price, and what can be saved of it. */
function Behind({ usual, rows, counted }: Limit) {
  const { t, language } = useLanguage()
  const { because, follows } = atMost(language, usual)
  return (
    <div className="best-most">
      <p>
        <Coded text={because} />
      </p>
      <table>
        <thead>
          <tr>
            <th scope="col">{t('Of the price of one job', 'Do preço de uma tarefa')}</th>
            <td aria-hidden="true" />
            <th scope="col" data-part="read">
              {t('Claude reads', 'O Claude lê')}
            </th>
            <th scope="col" data-part="most">
              {t('Saved at most', 'Poupa no máximo')}
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.test}>
              <th scope="row">{row.name[language]}</th>
              <td aria-hidden="true">
                <Shares row={row} />
              </td>
              <td>{ofPrice(language, row.read)}</td>
              <td>
                <b>{ofPrice(language, row.most)}</b>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p>
        {follows} <a href={counted}>{t('How we counted', 'Como contamos')}</a>
      </p>
    </div>
  )
}

/** Where the price of a usual job goes and how much of it can be saved at most; the reason is one click away. */
export function AtMost(limit: Limit) {
  const { t, language } = useLanguage()
  const { usual } = limit
  const { figure, says } = atMost(language, usual)
  return (
    <Part
      id="best-price"
      title={
        usual.parts
          ? t('Where the price of a usual job goes', 'Para onde vai o preço de uma tarefa comum')
          : t('What a whole job can save at most', 'Quanto uma tarefa inteira pode poupar no máximo')
      }
      say={
        usual.parts &&
        t(
          'A tool that shortens what commands print reaches only the first part.',
          'Quem encurta a saída dos comandos só mexe na primeira parte.',
        )
      }
    >
      {usual.parts && <PriceBar parts={usual.parts} soon={usual.soonAfter?.parts.beginning} />}
      <p className="best-most-says">
        <b>{figure}</b> {says}
      </p>
      <Fold
        title={t('Why so little', 'Por que tão pouco')}
        note={t('and what other kinds of jobs can save', 'e quanto outros tipos de tarefa podem poupar')}
      >
        <Behind {...limit} />
      </Fold>
    </Part>
  )
}

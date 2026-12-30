import { Fragment } from 'react'
import { Fold } from '../../figures/fold.tsx'
import { Part } from '../../figures/page.tsx'
import { whenSeen } from '../../figures/motion.tsx'
import { vars } from '../../kit/cx.ts'
import '../../kit/styles/stage.css'
import { useLanguage } from '../use-language.ts'
import type { Limit } from './data.server.ts'
import { PriceBar, PriceWords } from './price-bar.tsx'
import { atMost, ofPrice } from './words.ts'

/** The clay of each part: dark for what Claude reads, the colour of the product for what can be saved. */
const CLAY = { read: 'block', most: 'pigment' } as const

const PARTS = ['read', 'most'] as const

/** The price of a job as the whole groove, with what Claude reads and what can be saved of it as two rolls. */
const Shares = ({ row }: { row: Limit['rows'][number] }) => (
  <span className="best-shares k-groove">
    {PARTS.map((part) => (
      <i
        key={part}
        className="k-roll k-grow"
        data-tone={CLAY[part]}
        ref={whenSeen}
        style={vars({ '--share': `${row[part]}%` })}
      />
    ))}
  </span>
)

/** A short piece of the roll that stands for a part, before its name. */
const Sample = ({ of: part }: { of: (typeof PARTS)[number] }) => (
  <span className="best-sample k-groove" aria-hidden="true">
    <i className="k-roll" data-tone={CLAY[part]} />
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
        {t(
          'That is all shorter ways without a loss, together, of the price of a usual job.',
          'São todos os jeitos mais curtos sem perda, juntos, no preço de uma tarefa comum.',
        )}
        {usual.parts &&
          t(
            ' A tool that shortens what commands print reaches only the first part.',
            ' Quem encurta a saída dos comandos só mexe na primeira parte.',
          )}
      </p>
      {usual.parts && <PriceWords soon={usual.soonAfter?.parts.beginning} />}
      <p>
        <Coded text={because} />
      </p>
      <table>
        <thead>
          <tr>
            <th scope="col">{t('Of the price of one job', 'Do preço de uma tarefa')}</th>
            <td aria-hidden="true" />
            <th scope="col">
              <Sample of="read" /> {t('Claude reads', 'O Claude lê')}
            </th>
            <th scope="col">
              <Sample of="most" /> {t('Saved at most', 'Poupa no máximo')}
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

/** Where the price of a usual job goes and how much of it can be saved at most; everything else is one click away. */
export function AtMost(limit: Limit) {
  const { t, language } = useLanguage()
  const { usual } = limit
  return (
    <Part
      id="best-price"
      title={
        usual.parts
          ? t('Where the price goes', 'Para onde vai o preço')
          : t('How much one can save', 'Quanto dá para poupar')
      }
      say={t('In a usual job with Claude.', 'Em uma tarefa comum com o Claude.')}
    >
      {usual.parts && <PriceBar parts={usual.parts} />}
      <p className="best-most-says">
        <b>{ofPrice(language, usual.most)}</b>{' '}
        {t(
          'is the most that shorter commands save without a loss.',
          'é o máximo que comandos mais curtos poupam sem perda.',
        )}
      </p>
      <Fold title={t('Why so little', 'Por que tão pouco')}>
        <Behind {...limit} />
      </Fold>
    </Part>
  )
}

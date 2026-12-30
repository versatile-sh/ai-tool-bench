import { Link } from 'react-router'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import type { StartChange } from '../../../src/data/start-prices.ts'
import type { Words } from '../../../src/data/status.ts'
import { decimal, int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { Fold } from '../../figures/fold.tsx'
import { Command } from '../how/command.tsx'
import { againstWords, share } from '../score/words.ts'
import { GONE } from '../start/words.ts'
import { useLanguage } from '../use-language.ts'
import type { LightStart as Light } from './gains.server.ts'
import { Row, Turn, Version, WHOLE } from './way.tsx'

const rangeOf = (language: LanguageId, { range: [low, high] }: StartChange): string => {
  const [least, most] = [-high, -low].map((value) => decimal(language, value))
  return language === 'en' ? `${least}% to ${most}%` : `${least}% a ${most}%`
}

/** What a start takes off the price; a calculated one is said without a digit that nobody measured. */
function savedBy(language: LanguageId, { change, range, calculated }: StartChange): string {
  if (range[1] >= 0) return language === 'en' ? 'no clear difference' : 'sem diferença clara'
  const size = calculated ? `${int(language, Math.abs(change))}%` : share(language, change)
  if (language === 'en') return `${calculated ? 'about ' : ''}${size} cheaper`
  return `${calculated ? 'cerca de ' : ''}${size} mais barato`
}

const STARTS: { id: 'alone' | 'soon' | 'stored'; name: Words; note?: Words }[] = [
  { id: 'alone', name: { en: 'A session on its own', 'pt-br': 'Uma sessão sozinha' } },
  { id: 'soon', name: { en: 'Right after another one', 'pt-br': 'Logo depois de outra' } },
  {
    id: 'stored',
    name: { en: 'All of the start already stored', 'pt-br': 'O começo todo já guardado' },
    note: { en: 'calculated', 'pt-br': 'calculado' },
  },
]

const COUNTED =
  'https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/TOKENS-AND-PRICE.md#what-a-smaller-start-saves'

/** The second test of the same start, where it did not repeat the first. */
function Again({ of: { again } }: { of: Light }) {
  const { t, path } = useLanguage()
  if (!again) return null
  const said = (language: LanguageId) => [
    savedBy(language, again.prices.alone),
    savedBy(language, again.prices.soon),
    savedBy(language, again.prices.stored),
  ]
  const [aloneEn, soonEn, storedEn] = said('en')
  const [alonePt, soonPt, storedPt] = said('pt-br')
  return (
    <p>
      {t(
        `A second test with ${int('en', again.prices.jobs)} new jobs: ${aloneEn} on its own, ${soonEn} right after another session, and ${storedEn} with all of the start stored. Right jobs: ${int('en', again.right[1].passed)} of ${int('en', again.right[1].total)}, against ${int('en', again.right[0].passed)}. So it stays off.`,
        `Um segundo teste com ${int('pt-br', again.prices.jobs)} tarefas novas: ${alonePt} numa sessão sozinha, ${soonPt} logo depois de outra e ${storedPt} com o começo todo guardado. Tarefas certas: ${int('pt-br', again.right[1].passed)} de ${int('pt-br', again.right[1].total)}, contra ${int('pt-br', again.right[0].passed)}. Por isso fica desligado.`,
      )}{' '}
      <Link to={path(again.href)}>{t('The second test', 'O segundo teste')}</Link>
    </p>
  )
}

/** The only four tools choice: it saves more and takes more away. */
function OnlyFour({ of: { four, gone } }: { of: Light }) {
  const { t, language } = useLanguage()
  if (!four) return null
  const count = (value: number) => int(language, value)
  return (
    <Fold
      title={t(
        'Only four tools: saves more, takes more away',
        'Só quatro ferramentas: economiza mais, tira mais',
      )}
    >
      <div className="ren-why">
        <p>
          {t(
            `${savedBy('en', four.prices.alone)} on its own, ${savedBy('en', four.prices.soon)} right after another session, and ${savedBy('en', four.prices.stored)} with all of the start stored. Right jobs: ${count(four.right[1].passed)} of ${count(four.right[1].total)}, against ${count(four.right[0].passed)}.`,
            `${savedBy('pt-br', four.prices.alone)} numa sessão sozinha, ${savedBy('pt-br', four.prices.soon)} logo depois de outra e ${savedBy('pt-br', four.prices.stored)} com o começo todo guardado. Tarefas certas: ${count(four.right[1].passed)} de ${count(four.right[1].total)}, contra ${count(four.right[0].passed)}.`,
          )}
        </p>
        <p>{t('What you give up:', 'Do que você abre mão:')}</p>
        <ul className="gn-gone">
          {GONE.map((one) => (
            <li key={one.en}>{one[language]}</li>
          ))}
        </ul>
        <a href={gone}>{t('The whole list', 'A lista completa')}</a>
        <Version of={four.when} />
      </div>
    </Fold>
  )
}

/** The start of every session with less in it: a choice of the person, with its three prices. */
export function LightStart({ of }: { of: Light }) {
  const { t, language, path } = useLanguage()
  const { prices, right, when, way, href } = of
  const [without, own] = right
  const count = (value: number) => int(language, value)
  return (
    <section className="gn-group gn-start" aria-labelledby="gn-start">
      <div className="gn-head">
        <h3 id="gn-start">
          {t('The widest gain: a lighter start', 'O ganho mais amplo: começar mais leve')}
        </h3>
        <Turn how={when.how} />
        <p>
          {t(
            'Every session begins with a long list of tools and skills. This one leaves out four tools and shortens the skills.',
            'Toda sessão começa com uma longa lista de ferramentas e skills. Esta deixa quatro ferramentas de fora e encurta as skills.',
          )}{' '}
          {t(
            `Right jobs: ${count(own.passed)} of ${count(own.total)}, against ${count(without.passed)} without it.`,
            `Tarefas certas: ${count(own.passed)} de ${count(own.total)}, contra ${count(without.passed)} sem isso.`,
          )}{' '}
          {t('Claude may miss a skill.', 'O Claude pode deixar passar uma skill.')}
        </p>
      </div>
      <ul className="gn-ways">
        {STARTS.map(({ id, name, note }) => (
          <li key={id}>
            <Row
              name={
                <span>
                  {name[language]}
                  {note && <small> {note[language]}</small>}
                </span>
              }
              after={WHOLE + prices[id].change}
              tone="even"
              number={savedBy(language, prices[id])}
              reason={own.passed < without.passed && againstWords(language, own.passed, without.passed)}
            />
          </li>
        ))}
      </ul>
      <Again of={of} />
      <div className="gn-more">
        <Fold title={t('How to use it, and how we counted', 'Como usar, e como contamos')}>
          <div className="ren-why">
            <Command
              label={t(
                'Switch it on, then start Claude Code with it',
                'Ligue e comece o Claude Code com ele',
              )}
              text={`${PROGRAM_ID} switch ${way} on && ${PROGRAM_ID} claude`}
            />
            <p>
              {t(
                `${count(prices.jobs)} jobs in ${count(prices.projects)} projects. The 95% ranges of the saving: ${rangeOf(language, prices.alone)} for a session on its own, ${rangeOf(language, prices.soon)} right after another one, and ${rangeOf(language, prices.stored)} with all of the start stored. No session ran like the last one: we calculated it.`,
                `${count(prices.jobs)} tarefas em ${count(prices.projects)} projetos. As faixas de 95% da economia: ${rangeOf(language, prices.alone)} numa sessão sozinha, ${rangeOf(language, prices.soon)} logo depois de outra e ${rangeOf(language, prices.stored)} com o começo todo guardado. Nenhuma sessão rodou como a última: nós calculamos.`,
              )}
            </p>
            <Version of={when} />
            <p className="gn-links">
              <Link to={path(href)}>{t('The test', 'O teste')}</Link>
              <a href={COUNTED}>{t('How we counted', 'Como contamos')}</a>
            </p>
          </div>
        </Fold>
        <OnlyFour of={of} />
      </div>
    </section>
  )
}

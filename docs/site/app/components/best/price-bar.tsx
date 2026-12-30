import type { PriceParts } from '../../../src/data/ceilings.ts'
import type { Words } from '../../../src/data/status.ts'
import { whenSeen } from '../../figures/motion.tsx'
import { vars } from '../../kit/cx.ts'
import { Facts } from '../../kit/page.tsx'
import '../../kit/styles/stage.css'
import { useLanguage } from '../use-language.ts'
import { ofPrice, soonAfterWords } from './words.ts'

const PARTS: { part: keyof PriceParts; name: Words; what: Words }[] = [
  {
    part: 'read',
    name: { en: 'Claude reads', 'pt-br': 'O Claude lê' },
    what: { en: 'files and what commands print', 'pt-br': 'arquivos e o que os comandos imprimem' },
  },
  {
    part: 'written',
    name: { en: 'Claude writes', 'pt-br': 'O Claude escreve' },
    what: { en: 'code, commands and the answer', 'pt-br': 'código, comandos e a resposta' },
  },
  {
    part: 'beginning',
    name: { en: 'The beginning', 'pt-br': 'O começo' },
    what: {
      en: 'rules, tools and your request',
      'pt-br': 'regras, ferramentas e o seu pedido',
    },
  },
  {
    part: 'reasoning',
    name: { en: 'Reasoning', 'pt-br': 'Raciocínio' },
    what: { en: 'what it thinks before it writes', 'pt-br': 'o que ele pensa antes de escrever' },
  },
]

/** Where the price of a usual job goes: one groove with four pieces, and under each piece its number and its name. */
export function PriceBar({ parts }: { parts: PriceParts }) {
  const { language } = useLanguage()
  const widths = PARTS.map(({ part }) => `minmax(0, ${parts[part]}fr)`).join(' ')
  return (
    <div className="price-parts" style={vars({ '--widths': widths })}>
      <div className="price-bar k-groove" aria-hidden="true">
        {PARTS.map(({ part }) => (
          <i key={part} className="k-grow" data-price={part} ref={whenSeen} />
        ))}
      </div>
      <ul>
        {PARTS.map(({ part, name }) => (
          <li key={part} data-price={part}>
            <b>{ofPrice(language, parts[part])}</b> <span>{name[language]}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** What each piece of the price is; `soon` is the part of the beginning when another session was there shortly before. */
export function PriceWords({ soon }: { soon?: number }) {
  const { language } = useLanguage()
  return (
    <Facts
      items={PARTS.map(({ part, name, what }) => [
        name[language],
        part === 'beginning' && soon !== undefined
          ? `${what[language]}; ${soonAfterWords(language, soon)}`
          : what[language],
      ])}
    />
  )
}

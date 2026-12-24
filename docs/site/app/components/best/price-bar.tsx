import type { PriceParts } from '../../../src/data/ceilings.ts'
import type { Words } from '../../../src/data/status.ts'
import { whenSeen } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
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

/**
 * Where the price of a usual job goes: one bar in four pieces, and under each piece its number and its name.
 * `soon` is the part of the beginning when another session was there shortly before.
 */
export function PriceBar({ parts, soon }: { parts: PriceParts; soon?: number }) {
  const { language } = useLanguage()
  const widths = PARTS.map(({ part }) => `minmax(0, ${parts[part]}fr)`).join(' ')
  return (
    <div className="price-parts" style={vars({ '--widths': widths })}>
      <div className="price-bar" aria-hidden="true">
        {PARTS.map(({ part }) => (
          <i key={part} className="k-grow" data-price={part} ref={whenSeen} />
        ))}
      </div>
      <ul>
        {PARTS.map(({ part, name, what }) => (
          <li key={part} data-price={part}>
            <b>{ofPrice(language, parts[part])}</b> <span>{name[language]}</span>{' '}
            <small>{what[language]}</small>
            {part === 'beginning' && soon !== undefined && <small>{soonAfterWords(language, soon)}</small>}
          </li>
        ))}
      </ul>
    </div>
  )
}

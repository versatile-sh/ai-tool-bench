import type { Ceiling } from '../../../src/data/ceilings.ts'
import type { Words } from '../../../src/data/status.ts'
import { whenSeen } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import { ofPrice } from './words.ts'

type Parts = NonNullable<Ceiling['parts']>

const PARTS: { part: keyof Parts; name: Words; what: Words }[] = [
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

/** Where the price of a usual job goes: one bar for the whole price, and under it each part with its number. */
export function PriceBar({ parts }: { parts: Parts }) {
  const { language } = useLanguage()
  return (
    <div className="price-parts">
      <div className="price-bar" aria-hidden="true">
        {PARTS.map(({ part }) => (
          <i key={part} data-price={part} style={vars({ '--share': parts[part] })}>
            <b className="k-grow" ref={whenSeen} />
          </i>
        ))}
      </div>
      <ul>
        {PARTS.map(({ part, name, what }) => (
          <li key={part} data-price={part}>
            <b>{ofPrice(language, parts[part])}</b> <span>{name[language]}</span>{' '}
            <small>{what[language]}</small>
          </li>
        ))}
      </ul>
    </div>
  )
}

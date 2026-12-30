import { Coded } from '../select/line.tsx'
import type { SwitchOn } from '../../../src/data/short-outputs.server.ts'
import { isFlavor, LENGTHS } from '../../../src/data/flavor-lengths.ts'
import { int } from '../../../src/format.ts'
import { State } from '../../figures/state.tsx'
import { lengthWords } from '../flavors/words.ts'
import { useLanguage } from '../use-language.ts'
import './switch-on.css'

/** Right answers for each command, from the short form and from the plain output. Yellow where the short form got fewer. */
function Cells({ of }: { of: SwitchOn }) {
  const { t, language } = useLanguage()
  return (
    <ul className="sw-cells">
      {of.commands.map(({ command, plain, short, of: all }) => (
        <li key={command} className="k-slab" data-fewer={short < plain || undefined}>
          <code>{command}</code>{' '}
          {isFlavor(command) && (
            <span className="sw-length">{lengthWords(language, LENGTHS[command]).short}</span>
          )}{' '}
          <span className="sw-short">
            {t('short', 'curta')}{' '}
            <b>
              {int(language, short)} {t('of', 'de')} {int(language, all)}
            </b>
          </span>{' '}
          <span className="sw-plain">
            {t('plain', 'comum')} {int(language, plain)} {t('of', 'de')} {int(language, all)}
          </span>
        </li>
      ))}
    </ul>
  )
}

const Verdict = () => {
  const { t } = useLanguage()
  return (
    <State is="even">
      {t('Shorter output, whole job not tested yet', 'Saída mais curta, tarefa inteira ainda sem teste')}
    </State>
  )
}

/** What the yellow and the higher counts mean, only as far as the shown numbers have them. */
function useReading(of: SwitchOn): string {
  const { t } = useLanguage()
  const fewer = of.commands.some(({ plain, short }) => short < plain)
  const more = of.commands.some(({ plain, short }) => short > plain)
  return [
    fewer && t('Yellow marks where the short one got fewer.', 'O amarelo marca onde a curta acertou menos.'),
    more &&
      t(
        'More right answers with the short one are no sign of better work: most questions ask for just what the short form prints.',
        'Mais respostas certas com a curta não são sinal de um trabalho melhor: a maioria das perguntas pede justo o que a forma curta mostra.',
      ),
  ]
    .filter(Boolean)
    .join(' ')
}

/** The commands in the card of a tool, under its proven result and apart from it. */
export function SwitchOnCard({ of }: { of: SwitchOn }) {
  const { t } = useLanguage()
  const reading = useReading(of)
  return (
    <section className="sw sw-card" aria-labelledby="sw-card">
      <header>
        <h3 id="sw-card">{t('Commands you may switch on', 'Comandos que você pode ligar')}</h3>
        <Verdict />
      </header>
      <p>
        <Coded>
          {t(
            'The result above is for JSON only. These are off until you switch them on, or until `setsuzoku start` does. How much shorter each output is, and right answers with it and with the plain one.',
            'O resultado acima vale só para JSON. Estes ficam desligados até você ligar, ou até o `setsuzoku start` ligar. Quanto cada saída encurta, e as respostas certas com ela e com a comum.',
          )}
        </Coded>{' '}
        {reading}
      </p>
      <Cells of={of} />
    </section>
  )
}

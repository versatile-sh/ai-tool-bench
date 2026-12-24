import { PROGRAM } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import { Button, Marked, PageHead } from '../../kit/index.tsx'
import { Phosphor, type Drawing } from '../../kit/phosphor.tsx'
import { useLanguage } from '../use-language.ts'
import { INSTALL, LIST, NOT_PUBLIC, SEE, WHAT } from './words.ts'

const STEPS: { drawing: Drawing; name: Words; said: Words }[] = [
  {
    drawing: 'chat-dots',
    name: { en: 'You use Claude as always', 'pt-br': 'Você usa o Claude como sempre' },
    said: {
      en: 'Your commands run first, exactly as they were written.',
      'pt-br': 'Os seus comandos rodam primeiro, exatamente como foram escritos.',
    },
  },
  {
    drawing: 'magnifying-glass',
    name: { en: `${PROGRAM} looks at our tests`, 'pt-br': `O ${PROGRAM} olha os nossos testes` },
    said: {
      en: 'For each command, and for each text that you give it before you paste it.',
      'pt-br': 'Para cada comando, e para cada texto que você passa por ele antes de colar.',
    },
  },
  {
    drawing: 'scissors',
    name: { en: 'It calls a tool only where it wins', 'pt-br': 'Ele só chama a ferramenta que ganha' },
    said: {
      en: 'Proven: it saves, and the work stays right. Everything else stays untouched.',
      'pt-br': 'Com prova: ela economiza, e o trabalho continua certo. No resto ele não toca.',
    },
  },
]

/** What our own program is, for somebody who never heard of it: one sentence, the way to install it, three steps. */
export function Hero({ repository }: { repository: string }) {
  const { t, language } = useLanguage()
  return (
    <>
      <PageHead name={<Marked>{PROGRAM}</Marked>} say={WHAT[language]} />
      <div className="sel-get">
        <div className="sel-buttons">
          <Button href={`#${INSTALL}`} primary>
            {t(`Install ${PROGRAM}`, `Instalar o ${PROGRAM}`)}
          </Button>
          <Button href={`#${LIST}`}>{SEE[language]}</Button>
        </div>
        {!repository && <p className="sel-private">{NOT_PUBLIC[language]}</p>}
      </div>
      <ol className="sel-steps p-card k-card">
        {STEPS.map(({ drawing, name, said }) => (
          <li key={name.en}>
            <Phosphor name={drawing} />
            <h2>{name[language]}</h2>
            <p>{said[language]}</p>
          </li>
        ))}
      </ol>
    </>
  )
}

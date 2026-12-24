import { PROGRAM, PROGRAM_ID } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import { ProgramMark } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { Coded } from './line.tsx'

const STEPS: { name: Words; said: Words }[] = [
  {
    name: { en: 'Claude runs a command', 'pt-br': 'O Claude roda um comando' },
    said: {
      en: 'It runs first, exactly as Claude wrote it, under your own rules.',
      'pt-br': 'Ele roda primeiro, exatamente como o Claude escreveu, com as suas regras.',
    },
  },
  {
    name: { en: `${PROGRAM} looks at our tests`, 'pt-br': `O ${PROGRAM} olha os nossos testes` },
    said: {
      en: 'Is a tool proven for this command? The list is on your computer, and nothing is sent.',
      'pt-br':
        'Tem ferramenta comprovada para este comando? A lista fica no seu computador, e nada é enviado.',
    },
  },
  {
    name: { en: 'Claude reads less', 'pt-br': 'O Claude lê menos' },
    said: {
      en: 'If yes, Claude reads the short text of that tool. If not, or if the tool fails, it reads the original.',
      'pt-br':
        'Se tem, o Claude lê o texto curto dela. Se não tem, ou se a ferramenta falha, ele lê o original.',
    },
  },
]

/** How it works, in three steps side by side while the two leaves of the mark come together, and what is different for a text that a person pastes. */
export function Steps() {
  const { t, language } = useLanguage()
  return (
    <>
      <ol className="ren-steps">
        {STEPS.map(({ name, said }) => (
          <li key={name.en}>
            <ProgramMark />
            <h3>{name[language]}</h3>
            <p>{said[language]}</p>
          </li>
        ))}
      </ol>
      <p className="ren-note">
        <Coded>
          {t(
            `A text that you paste goes through \`${PROGRAM_ID} paste\` first, and you paste the short one.`,
            `Um texto que você cola passa antes por \`${PROGRAM_ID} paste\`, e você cola o curto.`,
          )}
        </Coded>
      </p>
    </>
  )
}

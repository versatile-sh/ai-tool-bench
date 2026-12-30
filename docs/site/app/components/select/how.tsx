import type { Words } from '../../../src/data/status.ts'
import { ProgramMark } from '../../figures/program-mark.tsx'
import { useLanguage } from '../use-language.ts'

const STEPS: { name: Words; said: Words }[] = [
  {
    name: { en: 'A command runs', 'pt-br': 'Um comando roda' },
    said: { en: 'Exactly as Claude wrote it.', 'pt-br': 'Do jeito que o Claude escreveu.' },
  },
  {
    name: { en: 'Our tests decide', 'pt-br': 'Os nossos testes decidem' },
    said: { en: 'The list is on your computer.', 'pt-br': 'A lista fica no seu computador.' },
  },
  {
    name: { en: 'Claude reads less', 'pt-br': 'O Claude lê menos' },
    said: {
      en: 'Without a clear saving, it reads the original.',
      'pt-br': 'Sem economia clara, ele lê o original.',
    },
  },
]

/** How it works, in three steps side by side while the two leaves of the mark come together; the questions hold the rest. */
export function Steps() {
  const { language } = useLanguage()
  return (
    <ol className="ren-steps">
      {STEPS.map(({ name, said }) => (
        <li key={name.en}>
          <ProgramMark />
          <h3>{name[language]}</h3>
          <p>{said[language]}</p>
        </li>
      ))}
    </ol>
  )
}

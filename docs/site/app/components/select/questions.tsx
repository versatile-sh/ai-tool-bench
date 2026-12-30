import { PROGRAM_ID } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import { Fold } from '../../figures/fold.tsx'
import { useLanguage } from '../use-language.ts'
import { Coded } from './line.tsx'
import { OWN_TEST_AT, WHAT } from './words.ts'

/** What people ask first. Each answer stands in the documents of the program or in our tests; the rest is left out. */
export const ASKED: { asks: Words; answer: Words }[] = [
  { asks: { en: 'What does it do?', 'pt-br': 'O que ele faz?' }, answer: WHAT },
  {
    asks: { en: 'Does it change what Claude answers?', 'pt-br': 'Ele muda o que o Claude responde?' },
    answer: {
      en: 'What is on ran in whole jobs with Claude, with it and without it, and the answers did not get worse. Where a text would lose something, it asks you first.',
      'pt-br':
        'O que está ligado rodou em tarefas inteiras com o Claude, com e sem ele, e as respostas não pioraram. Onde um texto perderia algo, ele pergunta antes.',
    },
  },
  {
    asks: { en: 'Does it change the command?', 'pt-br': 'Ele muda o comando?' },
    answer: {
      en: 'No. The command runs first, exactly as Claude wrote it, under your own rules. Only then the tool shortens what Claude reads.',
      'pt-br':
        'Não. O comando roda primeiro, exatamente como o Claude escreveu, com as suas regras. Só depois a ferramenta encurta o que o Claude lê.',
    },
  },
  {
    asks: { en: 'What happens when a tool fails?', 'pt-br': 'O que acontece quando uma ferramenta falha?' },
    answer: {
      en: 'You get the original. The same happens when the tool takes too long, or when its text is not shorter.',
      'pt-br':
        'Você recebe o original. O mesmo acontece quando a ferramenta demora demais, ou quando o texto dela não é mais curto.',
    },
  },
  {
    asks: { en: 'Does it send anything anywhere?', 'pt-br': 'Ele manda algo para algum lugar?' },
    answer: {
      en: 'No. It decides on your computer and sends nothing about you. It goes online only to fetch a tool that you add.',
      'pt-br':
        'Não. Ele decide no seu computador e não manda nada sobre você. Só usa a internet para buscar uma ferramenta que você adiciona.',
    },
  },
  {
    asks: { en: 'Which tools do I have to install?', 'pt-br': 'Quais ferramentas eu preciso instalar?' },
    answer: {
      en: 'None. You add the ones that you want, each from its own makers, and it checks that the file is the one that we tested. Without the tool, the command runs as always.',
      'pt-br':
        'Nenhuma. Você adiciona as que quiser, cada uma direto de quem a faz, e ele confere se o arquivo é o mesmo que testamos. Sem a ferramenta, o comando roda como sempre.',
    },
  },
  {
    asks: { en: 'Where does it help most?', 'pt-br': 'Onde ele mais ajuda?' },
    answer: {
      en: `At the start of a session, if you switch the lighter start on. Then with long data that you paste: run it through \`${PROGRAM_ID} paste\` first, and paste the short text. With commands in Claude Code it seldom acts: Claude mostly writes the short form by itself, or joins several commands in one line, and there it touches nothing. What a failed command prints also stays as it is.`,
      'pt-br': `No começo de uma sessão, se você ligar o começo mais leve. Depois, com dados longos que você cola: passe antes por \`${PROGRAM_ID} paste\` e cole o texto curto. Com comandos no Claude Code ele raramente age: o Claude quase sempre já escreve a forma curta, ou junta vários comandos numa linha, e aí ele não toca em nada. O que um comando que falhou imprime também fica como está.`,
    },
  },
  {
    asks: { en: 'How do I switch it on or off?', 'pt-br': 'Como eu ligo ou desligo?' },
    answer: {
      en: `Type \`${PROGRAM_ID}\`: its screen switches each call on or off. Another command stops all of it, and one more takes it back out of your settings, byte for byte.`,
      'pt-br': `Digite \`${PROGRAM_ID}\`: a tela dele liga ou desliga cada chamada. Outro comando para tudo, e mais um tira tudo das suas configurações, byte por byte.`,
    },
  },
]

/** The first questions with their answers, one open at a time, and at the end the way for a tool that is missing. */
export function Questions() {
  const { t, language } = useLanguage()
  return (
    <div className="ren-asked">
      {ASKED.map(({ asks, answer }) => (
        <Fold key={asks.en} title={asks[language]} name="ren-asked">
          <p>
            <Coded>{answer[language]}</Coded>
          </p>
        </Fold>
      ))}
      <Fold title={t('Is your tool missing?', 'Falta a sua ferramenta?')} name="ren-asked">
        <p>
          {t('A new result makes the list again. ', 'Um resultado novo refaz a lista. ')}
          <a href={OWN_TEST_AT}>{t('Test it with the same bench', 'Teste com a mesma bancada')}</a>.
        </p>
      </Fold>
    </div>
  )
}

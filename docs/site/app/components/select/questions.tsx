import type { Words } from '../../../src/data/status.ts'
import { Fold, Part } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { OWN_TEST_AT } from './words.ts'

/** What people ask first. Each answer stands in the documents of the program or in our tests; the rest is left out. */
export const ASKED: { asks: Words; answer: Words }[] = [
  {
    asks: { en: 'Does it change what Claude answers?', 'pt-br': 'Ele muda o que o Claude responde?' },
    answer: {
      en: 'What is on ran in whole jobs with Claude, with it and without it, and the answers did not get worse. Where a text would lose something, it asks you first.',
      'pt-br':
        'O que está ligado rodou em tarefas inteiras com o Claude, com e sem ele, e as respostas não pioraram. Onde um texto perderia algo, ele pergunta antes.',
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
      en: 'With long data that you paste. With commands in Claude Code it seldom acts: Claude mostly writes the short form by itself, or joins several commands in one line, and there it touches nothing.',
      'pt-br':
        'Com dados longos que você cola. Com comandos no Claude Code ele raramente age: o Claude quase sempre já escreve a forma curta, ou junta vários comandos numa linha, e aí ele não toca em nada.',
    },
  },
]

/** The first questions with their answers, what a new result does, and the way for a tool that is missing. */
export function Questions() {
  const { t, language } = useLanguage()
  return (
    <Part id="sel-asked" title={t('Short questions', 'Perguntas rápidas')}>
      <div className="sel-asked">
        {ASKED.map(({ asks, answer }) => (
          <Fold key={asks.en} title={asks[language]}>
            <p>{answer[language]}</p>
          </Fold>
        ))}
      </div>
      <p className="sel-after">
        {t(
          'A new result makes the list again. A tool that wins goes on, a tool that loses its proof goes off.',
          'Um resultado novo refaz a lista. A ferramenta que ganha liga, a que perde a prova desliga.',
        )}
      </p>
      <p className="sel-after">
        {t('Is your tool missing? ', 'Falta a sua ferramenta? ')}
        <a href={OWN_TEST_AT}>{t('Test it with the same bench', 'Teste com a mesma bancada')}</a>.
      </p>
    </Part>
  )
}

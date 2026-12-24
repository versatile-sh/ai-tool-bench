import type { ReactNode } from 'react'
import type { Recorded } from '../../../src/data/recorded.ts'
import { Fold } from '../../kit/motion.tsx'
import { useLanguage } from '../use-language.ts'
import { useClaude } from './claude.ts'
import { Copy } from './parts.tsx'

/** Five short questions, closed until asked. */
export function Faq({ repository, claude }: { repository: string; claude: Recorded }) {
  const { t } = useLanguage()
  const done = useClaude(claude)
  const asked: [string, ReactNode][] = [
    [
      t('What is a token?', 'O que é um token?'),
      t(
        'A small piece of text, often part of a word. An AI reads and writes in tokens, and its price is counted in them.',
        'Um pedacinho de texto, muitas vezes parte de uma palavra. A IA lê e escreve em tokens, e o preço é contado neles.',
      ),
    ],
    [
      t('Did an AI run these tests?', 'Uma IA rodou esses testes?'),
      done.ran
        ? t(
            `Some of them. Claude ran ${done.sessions} sessions for ${done.names}, each job with and without the tool. The other tests compare texts with a program, without an AI.`,
            `Alguns. O Claude rodou ${done.sessions} sessões para ${done.names}, cada tarefa com e sem a ferramenta. Os outros testes comparam textos com um programa, sem IA.`,
          ) + (done.toolsMissing && ` ${done.toolsMissing}`)
        : t(
            'Not the ones with results. A program compares the text with and without the tool. The jobs with Claude have no result yet.',
            'Não os que têm resultado. Um programa compara o texto com e sem a ferramenta. As tarefas com o Claude ainda não têm resultado.',
          ),
    ],
    [
      t('Is a shorter text always better?', 'Texto mais curto é sempre melhor?'),
      t(
        'No. If a name or a number is gone, the AI can answer wrong or has to ask again. That is why facts are counted.',
        'Não. Se um nome ou um número some, a IA pode errar ou precisar pedir de novo. Por isso os fatos são contados.',
      ),
    ],
    [
      t('Do you make any of these tools?', 'Vocês fazem alguma dessas ferramentas?'),
      t(
        'Only vxc, our own linter. It has its own page and is not in this list.',
        'Só o vxc, nosso linter. Ele tem página própria e não entra nesta lista.',
      ),
    ],
  ]
  const question = t(
    `Read ${repository}/tree/main/results and tell me which of these tools is worth it for me, and why.`,
    `Leia ${repository}/tree/main/results e me diga quais dessas ferramentas valem a pena para mim, e por quê.`,
  )
  return (
    <section className="hf-section" aria-labelledby="hf-faq">
      <header className="hf-head">
        <h2 id="hf-faq">{t('Ask us, or ask your AI', 'Pergunte a nós ou à sua IA')}</h2>
      </header>
      <div className="hf-questions">
        {asked.map(([title, answer]) => (
          <Fold key={title} title={title} name="hf-faq">
            <p>{answer}</p>
          </Fold>
        ))}
        <div className="hf-ask">
          <Fold
            title={t('Can I ask my own AI about this?', 'Posso perguntar para a minha IA?')}
            name="hf-faq"
          >
            <p>
              {t(
                'Yes. Every test and every result is a plain file in our public repository. Paste this into it:',
                'Pode. Todo teste e todo resultado é um arquivo simples no nosso repositório público. Cole isto nela:',
              )}
            </p>
            <div className="hf-repeat">
              <code className="hf-command">{question}</code>
              <Copy text={question} />
            </div>
          </Fold>
        </div>
      </div>
    </section>
  )
}

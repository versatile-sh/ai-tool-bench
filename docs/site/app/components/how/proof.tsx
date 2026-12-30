import { Panel, Cells } from '../../figures/panel.tsx'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import { Command } from './command.tsx'
import type { ProofData } from './how.server.ts'
import { More } from './more.tsx'

/** That every number is our own, the files behind one of them, and how a stranger runs it again. */
export function Proof({ data }: { data: ProofData }) {
  const { t, language } = useLanguage()
  const { files, commits } = data
  const chain = [
    { name: t('The test', 'O teste'), text: t('what is asked', 'o que é pedido'), file: files.case },
    { name: t('The result', 'O resultado'), text: t('every single value', 'cada valor'), file: files.result },
    {
      name: t('The second count', 'A segunda conta'),
      text: t('another program counts again', 'outro programa conta de novo'),
      file: files.recount,
    },
    {
      name: t('This site', 'Este site'),
      text: t('built from these files', 'feito destes arquivos'),
      file: files.index,
    },
  ]
  const wrong = [
    {
      was: t(
        'A tool that did not even start printed a short error, and it counted as a 94% saving.',
        'Uma ferramenta que nem abriu mostrou um erro curto, e isso contou como economia de 94%.',
      ),
      now: t(
        'A tool that fails, or prints nothing, stops the test.',
        'Uma ferramenta que falha, ou não mostra nada, interrompe o teste.',
      ),
      href: commits.broken,
    },
    {
      was: t(
        'Our first range promised to be right 95 times in 100. In trials it was right 77 to 94 times.',
        'Nossa primeira faixa prometia acertar 95 vezes em 100. Nos ensaios, acertou de 77 a 94.',
      ),
      now: t(
        'We use the one that falls short the least, and the trials are published.',
        'Usamos a que menos fica devendo, e os ensaios estão publicados.',
      ),
      href: commits.range,
    },
    {
      was: t(
        'We wrote that every report with a failed test was included. Nine of 39 were missing.',
        'Escrevemos que todos os relatórios com teste quebrado estavam lá. Faltavam nove de 39.',
      ),
      now: t(
        'All 39 are in, and we also look for what a person needs to repair the test.',
        'Os 39 estão lá, e agora procuramos também o que uma pessoa precisa para consertar o teste.',
      ),
      href: commits.reports,
    },
  ]
  return (
    <>
      <Panel
        as="h2"
        title={t('Every number here is ours', 'Todo número aqui é nosso')}
        note={t('Follow one to its files.', 'Siga um até os arquivos.')}
      >
        <ol className="how-chain">
          {chain.map((step) => (
            <li key={step.name} className="k-slab">
              <h3>{step.name}</h3>
              <p>{step.text}</p>
              <a href={step.file.url}>{step.file.path}</a>
            </li>
          ))}
        </ol>
      </Panel>
      <Panel
        as="h2"
        title={t('Run it again', 'Rode de novo')}
        note={t('Linux, Docker and Go. No key, no cost.', 'Linux, Docker e Go. Sem chave, sem custo.')}
      >
        <Cells columns={2}>
          <div>
            <Command
              label={`${displayTool(data.tool)}, ${data.name[language].toLowerCase()}`}
              text={data.command}
            />
          </div>
          <div>
            <Command
              label={t('Every number, with the second program', 'Todos os números, com o segundo programa')}
              text="cd recount && go run . .."
            />
          </div>
        </Cells>
        <More
          title={t('What is kept of a job with Claude', 'O que fica guardado de uma tarefa com o Claude')}
        >
          <ul className="how-words">
            <li>{t('The words that Claude received.', 'As palavras que o Claude recebeu.')}</li>
            <li>{t('Everything it did, step by step.', 'Tudo o que ele fez, passo a passo.')}</li>
            <li>
              {t('Every line it changed, and its last answer.', 'Cada linha que mudou e a última resposta.')}
            </li>
            <li>{t('What each hidden test said.', 'O que cada teste oculto disse.')}</li>
          </ul>
          <p>
            {t(
              'Running these jobs again needs a Claude account and uses its limit.',
              'Rodar estas tarefas de novo exige uma conta do Claude e gasta o limite dela.',
            )}
          </p>
        </More>
        <More title={t('What we got wrong and changed', 'O que erramos e mudamos')}>
          <ol className="how-wrong">
            {wrong.map((item) => (
              <li key={item.href}>
                <p>{item.was}</p>
                <p>{item.now}</p>
                <a href={item.href}>{t('The change', 'A mudança')}</a>
              </li>
            ))}
          </ol>
        </More>
      </Panel>
    </>
  )
}

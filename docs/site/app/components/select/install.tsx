import { PROGRAM_ID } from '../../../src/data/program.ts'
import { installLine } from '../../../src/data/select.ts'
import { Command } from '../how/command.tsx'
import { useLanguage } from '../use-language.ts'
import { Leaves } from './leaves.tsx'
import { NOT_PUBLIC } from './words.ts'

/** The commands that connect it, stop it and take it away, as its own README gives them. */
const START = `cd ~/.local/share/${PROGRAM_ID}-start`
const FIRST = `${START} && ${PROGRAM_ID} unit add units/jq.toml && ${PROGRAM_ID} table use table.tsv`
const CONNECT = `${PROGRAM_ID} setup --yes`

type Order = { label: string; text: string }

const Orders = ({ title, orders }: { title: string; orders: Order[] }) => (
  <section>
    <h3>{title}</h3>
    {orders.map(({ label, text }) => (
      <Command key={text} label={label} text={text} />
    ))}
  </section>
)

/** How one gets it, stops it and takes it away; as long as it has no public address there is no command to try. */
export function Install({ repository }: { repository: string }) {
  const { t, language } = useLanguage()
  if (!repository)
    return (
      <Leaves
        joined
        black={<b>{NOT_PUBLIC[language]}</b>}
        pink={<b>{t('Then one command installs it.', 'Aí um comando instala.')}</b>}
        beside={t('For Linux on an x86-64 processor.', 'Para Linux em processador x86-64.')}
        below={t(
          'One more switches it off, and one takes it back out of your settings, byte for byte.',
          'Mais um desliga, e outro tira tudo das suas configurações, byte por byte.',
        )}
      />
    )
  return (
    <>
      <div className="ren-install">
        <Orders
          title={t('To start', 'Para começar')}
          orders={[
            { label: t('1. Install it', '1. Instale'), text: installLine(repository) },
            {
              label: t(
                '2. Add the first tool and the list of today',
                '2. Adicione a primeira ferramenta e a lista de hoje',
              ),
              text: FIRST,
            },
            { label: t('3. Connect it to Claude Code', '3. Ligue ao Claude Code'), text: CONNECT },
          ]}
        />
        <Orders
          title={t('To stop it', 'Para parar')}
          orders={[
            {
              label: t('For one command, here wc -l', 'Para um comando, aqui wc -l'),
              text: `${PROGRAM_ID} switch rtk.wc off`,
            },
            { label: t('For everything, at once', 'Para tudo, na hora'), text: `${PROGRAM_ID} off` },
            {
              label: t(
                'To take it out of your settings, byte for byte',
                'Para tirar das suas configurações, byte por byte',
              ),
              text: `${PROGRAM_ID} removal --yes`,
            },
          ]}
        />
      </div>
      <p className="ren-note">
        {t('For Linux on an x86-64 processor. ', 'Para Linux em processador x86-64. ')}
        <a href={repository}>{t('Code on GitHub', 'Código no GitHub')}</a>
      </p>
    </>
  )
}

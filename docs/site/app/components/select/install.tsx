import { PROGRAM_ID } from '../../../src/data/program.ts'
import { installLine, type Source } from '../../../src/data/select.ts'
import { Command } from '../how/command.tsx'
import { useLanguage } from '../use-language.ts'
import { Leaves } from './leaves.tsx'
import { NOT_PUBLIC } from './words.ts'

/** The commands that connect it, stop it and take it away, as its own README gives them. */
const START = `cd ~/.local/share/${PROGRAM_ID}-start`
const FIRST = `${START} && ${PROGRAM_ID} unit add units/jq.toml && ${PROGRAM_ID} table use table.tsv`
const CONNECT = `${PROGRAM_ID} setup --yes`

/** Where it runs; the name of the processor never breaks. */
function RunsOn() {
  const { t } = useLanguage()
  return (
    <>
      {t('For Linux on ', 'Para Linux em ')}
      <span className="ren-whole">x86-64</span>.
    </>
  )
}

type Order = { label: string; text: string }

const Orders = ({ title, orders }: { title: string; orders: Order[] }) => (
  <section>
    <h3>{title}</h3>
    {orders.map(({ label, text }) => (
      <Command key={text} label={label} text={text} />
    ))}
  </section>
)

/** What stands in the place of the install line before there is a release: when it comes, and what one can do today. */
function NotYet({ repository }: Pick<Source, 'repository'>) {
  const { t, language } = useLanguage()
  return (
    <Leaves
      joined
      black={
        repository ? (
          <>
            <small>{t('The first version', 'A primeira versão')}</small>{' '}
            <b>{t('comes soon', 'sai em breve')}</b>
          </>
        ) : (
          <b>{NOT_PUBLIC[language]}</b>
        )
      }
      pink={
        repository ? (
          <>
            <small>{t('Today you can build it, with Docker', 'Hoje dá para compilar, com Docker')}</small>{' '}
            <code>./build.sh</code>
          </>
        ) : (
          <b>{t('Then one command installs it.', 'Aí um comando instala.')}</b>
        )
      }
      beside={
        <small>
          <RunsOn />
        </small>
      }
    />
  )
}

/** How one gets it, stops it and takes it away; before the first release there is no command to try. */
export function Install({ repository, released }: Source) {
  const { t } = useLanguage()
  if (!repository || !released) return <NotYet repository={repository} />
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
              label: t('For one call, here jq on pasted JSON', 'Para uma chamada, aqui jq em JSON colado'),
              text: `${PROGRAM_ID} switch jq.pasted-json off`,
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
        <RunsOn />
      </p>
    </>
  )
}

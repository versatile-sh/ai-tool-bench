import { PROGRAM, PROGRAM_ID } from '../../../src/data/program.ts'
import { installLine } from '../../../src/data/select.ts'
import { Part } from '../../kit/index.tsx'
import { Command } from '../how/command.tsx'
import { useLanguage } from '../use-language.ts'
import { INSTALL, NOT_PUBLIC } from './words.ts'

/** The commands that connect it, stop it and take it away, as its own README gives them. */
const START = `cd ~/.local/share/${PROGRAM_ID}-start`
const FIRST = `${START} && ${PROGRAM_ID} unit add units/jq.toml && ${PROGRAM_ID} table use table.tsv`
const CONNECT = `${PROGRAM_ID} setup --yes`

/** How one gets it, stops it and takes it away; as long as it has no public address there is no command to try. */
export function Install({ repository }: { repository: string }) {
  const { t, language } = useLanguage()
  const title = t(`Install ${PROGRAM}`, `Instalar o ${PROGRAM}`)
  if (!repository)
    return (
      <Part id={INSTALL} title={title} say={NOT_PUBLIC[language]}>
        <p className="sel-after">
          {t(
            'Then one command installs it, for Linux on an x86-64 processor. One more switches it off, and one takes it back out of your settings, byte for byte.',
            'Aí um comando instala, para Linux em processador x86-64. Mais um desliga, e outro tira tudo das suas configurações, byte por byte.',
          )}
        </p>
      </Part>
    )
  return (
    <Part
      id={INSTALL}
      title={title}
      say={t('For Linux on an x86-64 processor.', 'Para Linux em processador x86-64.')}
    >
      <div className="sel-install">
        <Command label={t('1. Install it', '1. Instale')} text={installLine(repository)} />
        <Command
          label={t(
            '2. Add the first tool and the list of today',
            '2. Adicione a primeira ferramenta e a lista de hoje',
          )}
          text={FIRST}
        />
        <Command label={t('3. Connect it to Claude Code', '3. Ligue ao Claude Code')} text={CONNECT} />
      </div>
      <h3>{t('To stop it', 'Para parar')}</h3>
      <div className="sel-install">
        <Command
          label={t('For one command, here `wc -l`', 'Para um comando, aqui `wc -l`').replaceAll('`', '')}
          text={`${PROGRAM_ID} switch rtk.wc off`}
        />
        <Command label={t('For everything, at once', 'Para tudo, na hora')} text={`${PROGRAM_ID} off`} />
        <Command
          label={t(
            'To take it out of your settings, byte for byte',
            'Para tirar das suas configurações, byte por byte',
          )}
          text={`${PROGRAM_ID} removal --yes`}
        />
      </div>
      <p className="sel-after">
        <a href={repository}>{t('Code on GitHub', 'Código no GitHub')}</a>
      </p>
    </Part>
  )
}

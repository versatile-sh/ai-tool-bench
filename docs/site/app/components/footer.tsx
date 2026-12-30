import { PROGRAM, PROGRAM_PAGE } from '../../src/data/program.ts'
import { suites } from '../../src/suites.ts'
import { AROUND } from '../../src/word.ts'
import { clay } from '../kit/clay-pieces.ts'
import { Family } from '../kit/family.tsx'
import { SiteFooter, type Outline } from '../kit/footer.tsx'
import { useLanguage } from './use-language.ts'

const [first] = suites

/** "a versatile benchmark": the letters of this site around the word of the family. */
const PHRASE: Outline = { width: 11508, at: 920.1, before: AROUND.slice(0, 1), after: AROUND.slice(1) }

/** Who made it, everything the site holds, the other products and the phrase of the site. */
export function Footer() {
  const { copy, t, path, language } = useLanguage()
  const code = first?.repository ?? ''
  return (
    <SiteFooter
      say={
        <p>
          {t('Made by', 'Feito pela')} <a href="https://versatile.sh">versatile.sh</a>
        </p>
      }
      round={[{ href: code, icon: 'github-logo', label: copy.nav.code }]}
      columns={[
        {
          title: t('Results', 'Resultados'),
          ways: [
            { href: path('/ai'), label: t('AI tools', 'Ferramentas de IA') },
            { href: path('/skills'), label: t('AI skills', 'Skills de IA') },
            { href: path('/vxc'), label: 'VXC' },
            { href: path('/best'), label: t('Best for each job', 'Melhor para cada tarefa') },
          ],
        },
        {
          title: PROGRAM,
          ways: [
            { href: path(PROGRAM_PAGE), label: t(`Use ${PROGRAM}`, `Usar o ${PROGRAM}`) },
            { href: path('/best'), label: t('What it calls and why', 'O que ele chama e por quê') },
          ],
        },
        {
          title: t('Method', 'Método'),
          ways: [
            { href: path('/how'), label: t('How we test', 'Como testamos') },
            { href: path('/llms.txt'), label: t('For your AI', 'Para a sua IA') },
            { href: '/data/v1/index.json', label: t('All data as JSON', 'Todos os dados em JSON') },
          ],
        },
        {
          title: t('Project', 'Projeto'),
          ways: [
            { href: code, label: 'GitHub' },
            { href: `${code}/blob/main/CONTRIBUTING.md`, label: t('Contribute', 'Contribuir') },
            { href: `${code}/blob/main/LICENSE`, label: t('License', 'Licença') },
          ],
        },
      ]}
      outline={PHRASE}
    >
      <Family
        lang={language === 'en' ? 'en' : 'pt'}
        pieces={{
          versatile: clay.ballTiny,
          vxc: clay.platypusTiny,
          live: clay.cameraTiny,
          mitoshi: clay.binocularsTiny,
        }}
      />
    </SiteFooter>
  )
}

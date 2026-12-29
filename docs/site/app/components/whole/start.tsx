import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { share } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Whole } from './data.server.ts'
import { MOVED } from './words.ts'

/** The result of the smaller start alone, because most of the saving above comes from it. */
export function WholeStart({ of }: { of: Whole['startAlone'] }) {
  const { t, language, path } = useLanguage()
  if (!of) return null
  const { price, soon, stored, held, href } = of
  const [without, own] = of.right
  const count = (value: number) => int(language, value)
  const said = ({ change, moved }: Whole['price']) =>
    moved === 'open' ? MOVED.open[language] : `${share(language, change)} ${MOVED[moved][language]}`
  return (
    <p className="whole-start">
      {t(
        'We tested the smaller start alone a second time',
        'Testamos o início menor sozinho uma segunda vez',
      )}
      : {said(price)}
      {soon &&
        t(`, and right after another session ${said(soon)}`, `, e logo depois de outra sessão ${said(soon)}`)}
      .{' '}
      {stored &&
        stored.range[0] < 0 &&
        stored.range[1] >= 0 &&
        t(
          'When another session has already stored the whole start, there is no clear difference.',
          'Quando outra sessão já guardou o início inteiro, não há diferença clara.',
        )}{' '}
      {t(
        `Right jobs: ${count(own.passed)} of ${count(own.total)}, against ${count(without.passed)} without it.`,
        `Tarefas certas: ${count(own.passed)} de ${count(own.total)}, contra ${count(without.passed)} sem ele.`,
      )}{' '}
      {!held &&
        t(
          'That does not prove that the work stays as good, so it has not earned a place as the default.',
          'Isso não prova que o trabalho continua tão bom, então ele não mereceu virar o padrão.',
        )}{' '}
      <Link to={path(href)} viewTransition>
        {t('Open that test', 'Abrir esse teste')}
      </Link>
    </p>
  )
}

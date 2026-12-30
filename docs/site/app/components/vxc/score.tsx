import { int, percent } from '../../../src/format.ts'
import { Fold } from '../../figures/fold.tsx'
import { Facts } from '../../kit/page.tsx'
import { useLanguage } from '../use-language.ts'
import type { Row } from './data.server.ts'

type Pick = (row: Row) => [number, number]

/** The repositories where vxc used more than golangci-lint, the worst one first, and by how many percent. */
export const lostIn = (rows: Row[], pick: Pick): { id: string; by: number }[] =>
  rows
    .flatMap((row) => {
      const [before, after] = pick(row)
      return after > before ? [{ id: row.id, by: (after / before - 1) * 100 }] : []
    })
    .toSorted((a, b) => b.by - a.by)

/** In how many repositories vxc was better and, behind a click, the ones where it was worse. */
export function Score({
  rows,
  pick,
  said,
}: {
  rows: Row[]
  pick: Pick
  said: { win: string; lose: string }
}) {
  const { t, language } = useLanguage()
  const lost = lostIn(rows, pick)
  const all = int(language, rows.length)
  const won = (
    <>
      {said.win} <b>{int(language, rows.length - lost.length)}</b> {t(`of ${all}`, `de ${all}`)}
    </>
  )
  return (
    <div className="vxc-score">
      {lost.length > 0 ? (
        <Fold
          title={won}
          note={
            <>
              {said.lose} <b>{int(language, lost.length)}</b>
            </>
          }
        >
          <Facts items={lost.map(({ id, by }) => [id, percent(language, by)])} />
        </Fold>
      ) : (
        <p>{won}</p>
      )}
    </div>
  )
}

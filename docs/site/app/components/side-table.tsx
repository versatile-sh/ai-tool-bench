import type { ReactNode } from 'react'
import { useLanguage } from './use-language.ts'

export type Column = {
  title: string
  note?: string
  /** The test does not say which side is better here, which the note below the table explains. */
  open?: boolean
  cells: ReactNode[]
}

/** The sides of a test as rows and what was measured as columns; on a phone each side becomes a column. */
export function SideTable({ sides, columns }: { sides: string[]; columns: Column[] }) {
  const { t } = useLanguage()
  return (
    <table className="side-table" style={{ gridTemplateRows: `repeat(${columns.length + 1}, auto)` }}>
      <thead>
        <tr>
          <th scope="col">
            <span className="hidden-label">{t('Side', 'Lado')}</span>
          </th>
          {columns.map((column) => (
            <th scope="col" key={column.title}>
              {column.title}
              {column.note && <small>{column.note}</small>}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {sides.map((side, index) => (
          <tr key={side}>
            <th scope="row">{side}</th>
            {columns.map((column) => (
              <td key={column.title}>{column.cells[index]}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  )
}

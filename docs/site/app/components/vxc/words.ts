import type { Words } from '../../../src/data/status.ts'
import type { TaskId } from './data.server.ts'

/** The tab of each task. */
export const TASK: Record<TaskId, Words> = {
  cold: { en: 'First check', 'pt-br': 'Primeira vez' },
  edit: { en: 'After one edit', 'pt-br': 'Depois de editar' },
  rerun: { en: 'Nothing changed', 'pt-br': 'Nada mudou' },
}

/** The other linter, always by its name. */
/** One repository said as the typical one. */
export const TYPICAL_REPOSITORY: Words = { en: 'A typical repository', 'pt-br': 'Um repositório típico' }

export const RIVAL = 'golangci-lint'
export const OURS = 'vxc'

/** The address of a task; the first one has the plain address of the page. */
export const taskPath = (id: TaskId): string => (id === 'cold' ? '/vxc' : `/vxc/${id}`)

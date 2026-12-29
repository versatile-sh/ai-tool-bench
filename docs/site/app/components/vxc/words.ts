import type { Words } from '../../../src/data/status.ts'
import type { TaskId } from './data.server.ts'

/** The tab of each task. */
export const TASK: Record<TaskId, Words> = {
  cold: { en: 'First check', 'pt-br': 'Primeira vez' },
  edit: { en: 'After one edit', 'pt-br': 'Depois de editar' },
  rerun: { en: 'Nothing changed', 'pt-br': 'Nada mudou' },
}

/** One repository said as the typical one. */
export const TYPICAL_REPOSITORY: Words = { en: 'A typical repository', 'pt-br': 'Um repositório típico' }

/** The other linter, always by its name. */
export const RIVAL = 'golangci-lint'
export const OURS = 'vxc'

/** Where a person gets it, what the button says, and the line that installs it. */
export const VXC_SITE = 'https://vxc.versatile.sh'
export const USE_VXC: Words = { en: `Use ${OURS}`, 'pt-br': `Usar o ${OURS}` }
export const VXC_INSTALL = 'curl -fsSL vxc.versatile.sh/install | sh'

/** What changes for somebody who has the other linter today. */
export const SWITCH: Words = {
  en: `${OURS} reads the configuration that you already have for ${RIVAL}.`,
  'pt-br': `O ${OURS} lê a configuração que você já tem no ${RIVAL}.`,
}

/** The address of a task; the first one has the plain address of the page. */
export const taskPath = (id: TaskId): string => (id === 'cold' ? '/vxc' : `/vxc/${id}`)

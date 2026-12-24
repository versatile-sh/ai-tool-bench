import { revision } from '../data/proof.server.ts'
import { dataVersion } from '../data/store.server.ts'
import { DATA } from './address.ts'
import { full } from './origin.ts'
import { absent } from './say.ts'

/** The form of the files for programs; a field that changes its meaning or goes away gives a new number. */
export const FORM = 'bench-data/1'

export type FileKind = 'index' | 'tool' | 'test' | 'skill' | 'best'

const NO_REVISION = absent(
  'This copy of the site does not know the commit it was built from.',
  'Esta cópia do site não sabe de qual commit foi feita.',
)

/** What every file says about itself. */
export function headOf<Kind extends FileKind>(kind: Kind) {
  const commit = revision()
  return {
    form: FORM,
    kind,
    schema: full(`${DATA}/schema.json`),
    data_version: dataVersion(),
    revision: commit === 'main' ? NO_REVISION : commit,
    licence: 'MIT',
  }
}

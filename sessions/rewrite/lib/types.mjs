// Fails when the finished code has a type or syntax error, or a name that nobody declares, that the code before the work did not have.
import { readdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join } from 'node:path'

const ts = createRequire(import.meta.url)('/inputs/typescript/package/lib/typescript.js')
const folder = process.argv[2]
const typed = process.argv[3] !== 'syntax'
const before = '/inputs/source'
const after = '/work/repo'
const unknownOrTwice = [2304, 2552, 2451, 2300]

const text = (path) => { try { return readFileSync(path, 'utf8') } catch { return '' } }

function errors (root) {
  const files = readdirSync(join(root, folder), { recursive: true, withFileTypes: true })
    .filter((f) => f.isFile() && (typed ? /\.ts$/ : /\.(js|mjs|cjs)$/).test(f.name)).map((f) => join(f.parentPath, f.name))
  const program = ts.createProgram(files, {
    target: ts.ScriptTarget.ESNext, module: ts.ModuleKind.ESNext, moduleResolution: ts.ModuleResolutionKind.Bundler,
    allowJs: !typed, checkJs: !typed, allowImportingTsExtensions: true, strict: true, noEmit: true, skipLibCheck: true, types: []
  })
  const changed = files.filter((path) => text(before + path.slice(root.length)) !== text(after + path.slice(root.length)))
  const names = () => changed.flatMap((path) => program.getSemanticDiagnostics(program.getSourceFile(path))).filter((d) => unknownOrTwice.includes(d.code))
  const list = [...program.getSyntacticDiagnostics(), ...(typed ? program.getSemanticDiagnostics() : names())]
  return list.map((d) => `${d.file?.fileName.slice(root.length)} ${d.code} ${ts.flattenDiagnosticMessageText(d.messageText, ' ')}`)
}

const known = errors(before)
for (const one of errors(after)) {
  const at = known.indexOf(one)
  if (at >= 0) {
    known.splice(at, 1)
  } else {
    console.log(one)
    process.exitCode = 1
  }
}

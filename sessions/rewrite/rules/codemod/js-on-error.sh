cat >/tmp/rule.js <<'END'
const swap = (list) => {
  const [source, code, ...rest] = list.children().filter((c) => c.isNamed() && c.kind() !== 'comment').map((c) => c.text())
  return list.replace(`(${[code, source, ...rest].join(', ')})`)
}
export default function transform(root) {
  const calls = root.filename().includes('src/compose/')
    ? root.root().findAll({ rule: { kind: 'call_expression', has: { field: 'function', regex: '(^|\\.)onError$' } } })
    : []
  const handlers = root.root().findAll({ rule: { kind: 'arrow_function', inside: { has: { field: 'type', regex: 'ComposeErrorHandler' } } } })
  const types = root.root().findAll({ rule: { kind: 'function_type', inside: { kind: 'type_alias_declaration', has: { field: 'name', regex: '^ComposeErrorHandler$' } } } })
  return root.root().commitEdits([...calls.map((n) => swap(n.field('arguments'))), ...[...handlers, ...types].map((n) => swap(n.field('parameters')))])
}
END
codemod jssg run --language typescript --allow-dirty --no-interactive -t src /tmp/rule.js

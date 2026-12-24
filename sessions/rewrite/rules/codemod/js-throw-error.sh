cat >/tmp/rule.js <<'END'
const order = [1, 0]
const swap = (list) => {
  const parts = list.children().filter((c) => c.isNamed() && c.kind() !== 'comment')
  return list.replace(`(${order.map((i) => parts[i]).concat(parts.slice(order.length)).map((c) => c.text()).join(', ')})`)
}
export default function transform(root) {
  const calls = root.root().findAll({ rule: { kind: 'call_expression', has: { field: 'function', regex: '(^|\\.)throwError$' } } })
  const definitions = root.root().findAll({ rule: { any: [{ kind: 'function_declaration', has: { field: 'name', regex: '^throwError$' } }] } })
  return root.root().commitEdits([...calls.map((n) => swap(n.field('arguments'))), ...definitions.map((n) => swap(n.field('parameters')))])
}
END
codemod jssg run --language typescript --allow-dirty --no-interactive -t src/parser /tmp/rule.js

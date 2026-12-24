cat >/tmp/rule.js <<'END'
const order = [1, 0]
const swap = (list) => {
  const parts = list.children().filter((c) => c.isNamed() && c.kind() !== 'comment')
  return list.replace(`(${order.map((i) => parts[i]).concat(parts.slice(order.length)).map((c) => c.text()).join(', ')})`)
}
export default function transform(root) {
  const calls = root.root().findAll({ rule: { kind: 'call_expression', has: { field: 'function', regex: '(^|\\.)newRequest$' } } })
  return root.root().commitEdits([...calls.map((n) => swap(n.field('arguments')))])
}
END
codemod jssg run --language go --allow-dirty --no-interactive -t . /tmp/rule.js
sed -i 's/func newRequest(method, url string)/func newRequest(url, method string)/' mux_test.go

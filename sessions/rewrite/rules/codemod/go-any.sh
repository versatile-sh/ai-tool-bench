cat >/tmp/rule.js <<'END'
export default function transform(root) {
  const nodes = root.root().findAll({ rule: { kind: 'interface_type', regex: '^interface\\s*\\{\\s*\\}$' } })
  return root.root().commitEdits(nodes.map((n) => n.replace('any')))
}
END
codemod jssg run --language go --allow-dirty --no-interactive -t . /tmp/rule.js

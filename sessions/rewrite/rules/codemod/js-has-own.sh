cat >/tmp/rule.js <<'END'
export default function transform(root) {
  const calls = root.root().findAll({ rule: { pattern: 'Object.prototype.hasOwnProperty.call' } })
  return root.root().commitEdits(calls.map((n) => n.replace('Object.hasOwn')))
}
END
codemod jssg run --language javascript --allow-dirty --no-interactive -t . /tmp/rule.js

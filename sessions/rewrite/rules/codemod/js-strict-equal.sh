cat >/tmp/rule.js <<'END'
export default function transform(root) {
  const uses = root.root().findAll({ rule: { pattern: 'assert.equal' } })
  return root.root().commitEdits(uses.map((n) => n.replace('assert.strictEqual')))
}
END
codemod jssg run --language javascript --allow-dirty --no-interactive -t test /tmp/rule.js

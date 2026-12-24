cat >/tmp/rule.js <<'END'
export default function transform(root) {
  const uses = root.root().findAll({ rule: { any: [{ kind: 'selector_expression', regex: '^ioutil\\.Discard$' }, { kind: 'interpreted_string_literal', regex: '^"io/ioutil"$' }] } })
  return root.root().commitEdits(uses.map((n) => n.replace(n.text().startsWith('"') ? '"io"' : 'io.Discard')))
}
END
codemod jssg run --language go --allow-dirty --no-interactive -t . /tmp/rule.js
gofmt -w .

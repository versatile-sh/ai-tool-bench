cat >/tmp/rule.js <<'END'
export default function transform(root) {
  const calls = root.root().findAll({ rule: { pattern: 'strings.Replace($S, $OLD, $NEW, -1)' } })
  return root.root().commitEdits(calls.map((n) => n.replace(`strings.ReplaceAll(${['S', 'OLD', 'NEW'].map((x) => n.getMatch(x).text()).join(', ')})`)))
}
END
codemod jssg run --language go --allow-dirty --no-interactive -t . /tmp/rule.js

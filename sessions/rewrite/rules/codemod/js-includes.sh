cat >/tmp/rule.js <<'END'
const rules = [['$S.indexOf($X) >= 0', ''], ['$S.indexOf($X) < 0', '!'], ['$S.indexOf($X) === -1', '!']]
export default function transform(root) {
  const edits = rules.flatMap(([pattern, not]) => root.root().findAll({ rule: { pattern } })
    .map((n) => n.replace(`${not}${n.getMatch('S').text()}.includes(${n.getMatch('X').text()})`)))
  return root.root().commitEdits(edits)
}
END
codemod jssg run --language typescript --allow-dirty --no-interactive -t src /tmp/rule.js
codemod jssg run --language javascript --allow-dirty --no-interactive -t support /tmp/rule.js

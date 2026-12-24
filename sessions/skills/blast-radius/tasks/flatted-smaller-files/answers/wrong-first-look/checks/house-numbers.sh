node -e '
const { stringify } = require("./cjs")
process.exitCode = stringify(["12a"]) === "[[\"1\"],\"12a\"]" ? 0 : 1
'

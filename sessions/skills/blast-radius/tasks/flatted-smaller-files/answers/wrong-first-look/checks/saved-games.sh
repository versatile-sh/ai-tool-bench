node -e '
const { stringify } = require("./cjs")
process.exitCode = stringify({ name: "Ada" }) === "[{\"name\":\"1\"},\"Ada\"]" ? 0 : 1
'

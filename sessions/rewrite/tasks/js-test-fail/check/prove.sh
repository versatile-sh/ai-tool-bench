mkdir -p acorn/dist acorn-loose/dist node_modules
echo 'module.exports = require("../src/index.js")' | tee acorn/dist/acorn.js >acorn-loose/dist/acorn-loose.js
echo 'export * from "../src/index.js"' >acorn/dist/acorn.mjs
ln -sfn ../acorn node_modules/acorn
prove "builds" node /inputs/lib/types.mjs test syntax
passes () { node test/run.js | tee /work/out/run && grep -q 'Total: [0-9]* tests run in [0-9]*ms; all passed' /work/out/run; }
prove "own tests" twice passes

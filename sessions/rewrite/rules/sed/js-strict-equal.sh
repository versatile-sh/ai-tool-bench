grep -rl --include='*.js' 'assert\.equal(' test | xargs sed -i 's/assert\.equal(/assert.strictEqual(/g'

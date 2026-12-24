grep -rl --include='*.js' 'Object.prototype.hasOwnProperty.call(' src test | xargs sed -i 's/Object\.prototype\.hasOwnProperty\.call(/Object.hasOwn(/g'

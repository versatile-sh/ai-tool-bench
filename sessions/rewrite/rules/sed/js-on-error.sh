sed -i -E "s/onError\(([^,]+), ([^,]+), (.+)/onError(\2, \1, \3/; s/ErrorHandler = \((\w+), (\w+), /ErrorHandler = (\2, \1, /" src/compose/*.ts

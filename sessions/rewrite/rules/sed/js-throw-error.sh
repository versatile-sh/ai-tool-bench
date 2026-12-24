sed -i -E "s/throwError\(state, (.*)\)( \}|;)?$/throwError(\1, state)\2/; s/function throwError \((state: \w+), (message: string)\)/function throwError (\2, \1)/" src/parser/*.ts

grep -rl --include='*.go' 'interface{}' . | xargs sed -i 's/interface{}/any/g'

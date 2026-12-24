grep -rl --include='*.go' 'DoTestCase(' . | xargs sed -i -E 's/DoTestCase\(([^,()]+), ([^,()]+), (t|t TestingT)\)/DoTestCase(\3, \1, \2)/'

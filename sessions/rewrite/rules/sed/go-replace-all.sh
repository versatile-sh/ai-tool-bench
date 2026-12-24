grep -rl --include='*.go' 'strings\.Replace(' . | xargs sed -i -E 's/strings\.Replace\((.*), -1\)/strings.ReplaceAll(\1)/'

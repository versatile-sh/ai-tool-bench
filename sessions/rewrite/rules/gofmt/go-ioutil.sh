grep -rl --include='*.go' '"io/ioutil"' . | xargs sed -i 's#"io/ioutil"#"io"#'
gofmt -w -r 'ioutil.Discard -> io.Discard' .

grep -rl --include='*.go' 'io/ioutil' . | xargs sed -i 's/ioutil\.Discard/io.Discard/; s#"io/ioutil"#"io"#'
gofmt -w .

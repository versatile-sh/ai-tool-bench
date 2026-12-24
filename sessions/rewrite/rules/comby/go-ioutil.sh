comby 'ioutil.Discard' 'io.Discard' .go -in-place
comby '"io/ioutil"' '"io"' .go -in-place
gofmt -w .

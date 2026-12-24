comby 'newRequest(:[method], :[url])' 'newRequest(:[url], :[method])' .go -in-place
comby 'func newRequest(url string, method)' 'func newRequest(url, method string)' .go -in-place

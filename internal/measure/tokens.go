package measure

import (
	"fmt"
	"sync"

	"github.com/pkoukk/tiktoken-go"
	tiktoken_loader "github.com/pkoukk/tiktoken-go-loader"
)

var encodings = map[string]func() *tiktoken.Tiktoken{
	mainEncoding: sync.OnceValue(func() *tiktoken.Tiktoken {
		return load(mainEncoding, `[^\r\n\p{L}\p{N}]?[\p{Lu}\p{Lt}\p{Lm}\p{Lo}\p{M}]*[\p{Ll}\p{Lm}\p{Lo}\p{M}]+(?i:'s|'ſ|'t|'re|'ve|'m|'ll|'d)?`+
			`|[^\r\n\p{L}\p{N}]?[\p{Lu}\p{Lt}\p{Lm}\p{Lo}\p{M}]+[\p{Ll}\p{Lm}\p{Lo}\p{M}]*(?i:'s|'ſ|'t|'re|'ve|'m|'ll|'d)?`+
			`|\p{N}{1,3}| ?[^\s\p{L}\p{N}]+[\r\n/]*|\s*[\r\n]+|\s+(?!\S)|\s+`)
	}),
	secondEncoding: sync.OnceValue(func() *tiktoken.Tiktoken {
		return load(secondEncoding, `'(?i:[sſdmt]|ll|ve|re)|(?>[^\r\n\p{L}\p{N}]?)(?>\p{L}+)|(?>\p{N}{1,3})`+
			`| ?(?>[^\s\p{L}\p{N}]+)(?>[\r\n]*)|(?>\s+)\z|\s*[\r\n]|\s+(?!\S)|\s`)
	}),
}

// Tokens counts tokens as OpenAI's tiktoken does, reading special markers as plain text.
// The encoding is o200k_base or cl100k_base; any other name is a programming error and panics.
func Tokens(text, encoding string) int {
	get, ok := encodings[encoding]
	if !ok {
		panic(fmt.Sprintf("measure: unknown encoding %q", encoding))
	}
	return len(get().EncodeOrdinary(text))
}

func load(name, pattern string) *tiktoken.Tiktoken {
	ranks, err := tiktoken_loader.NewOfflineLoader().LoadTiktokenBpe(name + ".tiktoken")
	if err != nil {
		panic(fmt.Sprintf("measure: read the embedded vocabulary %s: %v", name, err))
	}
	core, err := tiktoken.NewCoreBPE(ranks, nil, pattern)
	if err != nil {
		panic(fmt.Sprintf("measure: build the encoding %s: %v", name, err))
	}
	return tiktoken.NewTiktoken(core, &tiktoken.Encoding{Name: name, PatStr: pattern, MergeableRanks: ranks}, nil)
}

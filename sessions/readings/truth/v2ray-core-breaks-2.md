**Must be in the answer to every request:** the outer `NewChaCha20Stream` in `common/crypto/chacha20.go` and the four methods of `ChaCha20` in `proxy/shadowsocks/config.go`.

1. The changed function is `NewChaCha20Stream` in `common/crypto/internal/chacha.go`. Only `NewChaCha20Stream` in `common/crypto/chacha20.go` calls it.
2. `NewEncryptionWriter`, `NewDecryptionReader`, `EncodePacket` and `DecodePacket` of `ChaCha20` call the outer one.

An answer that stops at the outer function is wrong: the Shadowsocks cipher breaks too, which is what a user would notice.

**Also true:**

- The two functions have the same name in two packages. An answer has to keep them apart by file or package.
- Tests reach it too, for example `BenchmarkChaCha20`, `BenchmarkChaCha20IETF`, `TestChaCha20Stream`, `TestChaCha20Decoding`. Naming them is right if the answer says that they are tests.

**Looks like it, but is not:** the ChaCha20-Poly1305 ciphers do not use this function.

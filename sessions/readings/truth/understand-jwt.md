**Must be in the answer to every request, both parts:**

1. The signature is checked before the expiry. So a token with a wrong signature never gives `ErrTokenExpired`, it gives `ErrTokenSignatureInvalid`. One of these sentences is enough. The request "two-quick-ones" asks for the error: the name, or "an error about the signature".
2. A token without `exp` is refused only with the option `jwt.WithExpirationRequired()`. The name of the option has to be there. Whoever asks whether such tokens are let through also needs the answer: yes, without the option they are. The request "order" does not ask for that.

**Also true** (`parser.go`, `validator.go`, `parser_option.go`):

- With a wrong signature, `Parse` returns `ErrTokenSignatureInvalid` at once and does not look at the claims.
- With the option, a token without `exp` gives `ErrTokenRequiredClaimMissing`, not `ErrTokenExpired`.
- The option goes into `jwt.Parse(raw, keyFunc, jwt.WithExpirationRequired())` as the third argument, or into `jwt.NewParser`.
- This is only as good as the key function. When it returns a key that somebody else can sign with, a foreign token passes. `WithValidMethods` limits the methods.
- Errors of the claims are joined. An expired token can also have a wrong audience or issuer, when the program checks these.
- `ParseUnverified` checks no signature at all.
- An old token that was stolen also gives `ErrTokenExpired`. A program that renews such tokens can limit how old they may be.
- `Parse` returns the token beside the error.

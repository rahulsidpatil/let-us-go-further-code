# Chapter 07 - Secure Cloud-Native Architectures

Run `go test ./...`. The lab deliberately starts after cryptographic JWT
verification. Use a maintained OAuth/OIDC library to verify signature, allowed
algorithm, token type, and claims before applying this application policy. The
policy rejects incomplete configuration rather than panicking or silently using
security-sensitive defaults.

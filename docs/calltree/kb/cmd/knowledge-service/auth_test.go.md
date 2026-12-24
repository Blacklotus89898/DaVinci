---
generated_by: calltree
---
# DaVinci · cmd/knowledge-service/auth_test.go

## TestCheckHTTPAuthRefusesAnOpenNetworkAddress
DaVinci · `cmd/knowledge-service/auth_test.go:9` · go
- Calls: `checkHTTPAuth` (cmd/knowledge-service/main.go:273)
- Libraries: testing

## TestBearerAuth
DaVinci · `cmd/knowledge-service/auth_test.go:32` · go
- Calls: `bearerAuth` (cmd/knowledge-service/main.go:234)
- Guessed: `LRU.Set`? (internal/cache/cache.go:41)
- Libraries: net, testing

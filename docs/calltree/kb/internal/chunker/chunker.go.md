---
generated_by: calltree
---
# DaVinci · internal/chunker/chunker.go

## Split
DaVinci · `internal/chunker/chunker.go:31` · go
- Called by: `Server.toolGetTool` (mcp/server.go:855), `Server.toolRead` (mcp/server.go:456), `buildDoc` (internal/store/ingest.go:202)
- Calls: `isFence`, `splitLarge`, `stripFrontmatter`
- Tests: `TestSplitConsecutiveHeadings` (internal/chunker/chunker_test.go:65), `TestSplitEmpty` (internal/chunker/chunker_test.go:8), `TestSplitFrontmatter` (internal/chunker/chunker_test.go:108), `TestSplitIgnoresHeadingsInCodeFences` (internal/chunker/chunker_test.go:131), `TestSplitLargeChunkIsSplit` (internal/chunker/chunker_test.go:188), `TestSplitNoFrontmatter` (internal/chunker/chunker_test.go:122), `TestSplitNoHeadings` (internal/chunker/chunker_test.go:54), `TestSplitSections` (internal/chunker/chunker_test.go:29), `TestSplitSubsections` (internal/chunker/chunker_test.go:79), `TestSplitTildeFence` (internal/chunker/chunker_test.go:151), `TestSplitTitleOnly` (internal/chunker/chunker_test.go:15)
- Libraries: bufio, strings

## stripFrontmatter
DaVinci · `internal/chunker/chunker.go:97` · go
- Called by: `Split` (internal/chunker/chunker.go:31)
- Calls: `frontmatterBlock`

## frontmatterBlock
DaVinci · `internal/chunker/chunker.go:105` · go
- Called by: `FreshnessOf` (internal/chunker/chunker.go:136), `Tags` (internal/chunker/chunker.go:172), `stripFrontmatter` (internal/chunker/chunker.go:97)
- Libraries: strings

## FreshnessOf
DaVinci · `internal/chunker/chunker.go:136` · go
- Called by: `buildDoc` (internal/store/ingest.go:202)
- Calls: `frontmatterBlock`
- Tests: `TestFreshnessOf` (internal/chunker/freshness_test.go:8)
- Libraries: strings

## Tags
DaVinci · `internal/chunker/chunker.go:172` · go
- Called by: `buildDoc` (internal/store/ingest.go:202)
- Calls: `frontmatterBlock`
- Tests: `TestTags` (internal/chunker/chunker_test.go:162)
- Libraries: strings

## isFence
DaVinci · `internal/chunker/chunker.go:193` · go
- Called by: `Split` (internal/chunker/chunker.go:31)
- Libraries: strings

## splitLarge
DaVinci · `internal/chunker/chunker.go:200` · go
- Called by: `Split` (internal/chunker/chunker.go:31)
- Calls: `partHeading`
- Libraries: strings

## partHeading
DaVinci · `internal/chunker/chunker.go:232` · go
- Called by: `splitLarge` (internal/chunker/chunker.go:200)
- Libraries: fmt

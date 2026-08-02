package chunker

import "strings"

// This file holds the shared markdown line-classification primitives used by both
// the chunker (read path: markdown → index chunks) and the docs writer in mcp/
// (write path: updating a "## heading" section in a .md file on disk).
//
// Both paths previously carried their own "does this line start with #" logic with
// no awareness of fenced code blocks, so a shell comment such as
//
//	```bash
//	kubectl drain <node>
//	# after maintenance:
//	kubectl uncordon <node>
//	```
//
// was parsed as an H1 heading. On the read path that split the chunk mid-fence and
// dropped the tail of the command sequence from search results; on the write path it
// truncated the section and destroyed content in the canonical .md file. Keeping one
// implementation here means the two paths cannot drift apart again.

// maxHeadingLevel is the deepest ATX heading level recognised (CommonMark caps at 6).
const maxHeadingLevel = 6

// FenceTracker is a line-at-a-time state machine that tracks whether a markdown
// scan is currently inside a fenced code block (``` or ~~~ delimited).
//
// The zero value is ready to use. Feed every line of the document to Track in
// order; lines reported as fenced must never be interpreted as headings.
type FenceTracker struct {
	open   bool
	marker byte // '`' or '~' — the character that opened the current fence
	length int  // length of the opening fence run; the closing run must be >= this
}

// Track consumes the next line of the document and reports whether that line lies
// inside a fenced code block. The opening and closing fence lines themselves count
// as inside, since they are never headings either.
func (f *FenceTracker) Track(line string) bool {
	marker, length, info, isFence := parseFence(line)
	if f.open {
		// A closing fence uses the same character, is at least as long as the
		// opener, and carries no info string.
		if isFence && marker == f.marker && length >= f.length && info == "" {
			f.open = false
		}
		return true
	}
	if isFence {
		f.open, f.marker, f.length = true, marker, length
		return true
	}
	return false
}

// InFence reports whether the tracker is currently inside an unterminated fence.
func (f *FenceTracker) InFence() bool { return f.open }

// FenceMask returns a slice parallel to lines where element i reports whether
// lines[i] lies inside a fenced code block. Use it when a caller needs random
// access to fence state (e.g. finding a section's start and end in two passes).
func FenceMask(lines []string) []bool {
	mask := make([]bool, len(lines))
	var f FenceTracker
	for i, line := range lines {
		mask[i] = f.Track(line)
	}
	return mask
}

// HeadingLevel reports whether line is an ATX markdown heading ("# Title",
// "## Section", …). It returns the heading level (1-6) and the heading text with
// surrounding whitespace removed.
//
// Callers MUST rule out fenced lines first (see FenceTracker); this function
// deliberately looks at one line in isolation and cannot know about fences.
func HeadingLevel(line string) (level int, text string, ok bool) {
	i := 0
	for i < len(line) && line[i] == '#' {
		i++
	}
	if i == 0 || i > maxHeadingLevel {
		return 0, "", false
	}
	// An ATX heading requires whitespace between the hashes and the text.
	if i >= len(line) || (line[i] != ' ' && line[i] != '\t') {
		return 0, "", false
	}
	return i, strings.TrimSpace(line[i:]), true
}

// IsHeadingLine reports whether line is an ATX markdown heading at any level.
// Like HeadingLevel it is fence-unaware by design — check the fence state first.
func IsHeadingLine(line string) bool {
	_, _, ok := HeadingLevel(line)
	return ok
}

// parseFence recognises a code-fence delimiter line: three or more backticks or
// tildes, optionally preceded by up to three spaces. info is the trailing info
// string (e.g. "bash" in "```bash"), which is only permitted on an opening fence.
func parseFence(line string) (marker byte, length int, info string, ok bool) {
	i := 0
	for i < 3 && i < len(line) && line[i] == ' ' {
		i++
	}
	if i >= len(line) || (line[i] != '`' && line[i] != '~') {
		return 0, 0, "", false
	}
	marker = line[i]
	start := i
	for i < len(line) && line[i] == marker {
		i++
	}
	length = i - start
	if length < 3 {
		return 0, 0, "", false
	}
	info = strings.TrimSpace(line[i:])
	// A backtick info string may not itself contain a backtick (CommonMark), which
	// keeps inline code spans like `` `a` ``` from being mistaken for a fence.
	if marker == '`' && strings.ContainsRune(info, '`') {
		return 0, 0, "", false
	}
	return marker, length, info, true
}

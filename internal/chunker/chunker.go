package chunker

import (
	"bufio"
	"fmt"
	"strings"
)

// maxChunkChars is the soft upper bound on chunk content length.
// Chunks larger than this are split at paragraph boundaries.
const maxChunkChars = 2000

// Chunk is one indexable section of a markdown document.
type Chunk struct {
	Heading string
	Content string
}

// Split divides a markdown document into chunks.
//
// Splitting rules:
//   - Leading YAML frontmatter (--- ... ---) is stripped before parsing.
//   - Each # heading starts a new chunk (document title level).
//   - Each ## heading starts a new chunk.
//   - Each ### heading starts a new chunk whose heading is prefixed with the
//     parent ## heading ("Parent / Child") to preserve context.
//   - Lines inside a fenced code block (``` or ~~~) are never treated as
//     headings, so a shell comment like "# after maintenance:" stays with its
//     surrounding commands instead of splitting the chunk.
//   - Chunks whose content exceeds maxChunkChars are split at paragraph
//     boundaries with an index suffix on the heading ("Heading (2)", etc.).
func Split(markdown string) []Chunk {
	markdown = stripFrontmatter(markdown)

	var raw []Chunk
	var heading strings.Builder
	var content strings.Builder
	var parentH2 string // current ## heading context for ### chunks
	var fence FenceTracker

	flush := func() {
		h := strings.TrimSpace(heading.String())
		c := strings.TrimSpace(content.String())
		if h != "" || c != "" {
			raw = append(raw, Chunk{Heading: h, Content: c})
		}
		heading.Reset()
		content.Reset()
	}

	scanner := bufio.NewScanner(strings.NewReader(markdown))
	for scanner.Scan() {
		line := scanner.Text()

		// Fenced code blocks are opaque: nothing inside them can start a chunk.
		if fence.Track(line) {
			content.WriteString(line)
			content.WriteByte('\n')
			continue
		}

		level, text, isHeading := HeadingLevel(line)
		switch {
		case isHeading && level == 3:
			flush()
			if parentH2 != "" {
				heading.WriteString(parentH2 + " / " + text)
			} else {
				heading.WriteString(text)
			}
		case isHeading && level == 2:
			flush()
			parentH2 = text
			heading.WriteString(text)
		case isHeading && level == 1:
			flush()
			parentH2 = ""
			heading.WriteString(text)
		default:
			// Includes #### and deeper, which stay inside the enclosing chunk.
			content.WriteString(line)
			content.WriteByte('\n')
		}
	}
	flush()

	var chunks []Chunk
	for _, c := range raw {
		chunks = append(chunks, splitLarge(c)...)
	}
	return chunks
}

// stripFrontmatter removes a leading YAML frontmatter block (---\n...\n---\n).
func stripFrontmatter(s string) string {
	s = strings.TrimLeft(s, " \t\r\n")
	if !strings.HasPrefix(s, "---") {
		return s
	}
	rest := s[3:]
	// Opening --- must be followed immediately by a newline, not e.g. "---title".
	if len(rest) == 0 || (rest[0] != '\n' && rest[0] != '\r') {
		return s
	}
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return s
	}
	after := rest[idx+4:]
	// Skip the optional newline after the closing ---
	after = strings.TrimLeft(after, "\r\n")
	return after
}

// splitLarge splits a chunk whose content exceeds maxChunkChars at double-newline
// paragraph boundaries, adding an index suffix to the heading for each part.
func splitLarge(c Chunk) []Chunk {
	if len(c.Content) <= maxChunkChars {
		return []Chunk{c}
	}
	paragraphs := strings.Split(c.Content, "\n\n")
	var chunks []Chunk
	var buf strings.Builder
	part := 1

	for _, p := range paragraphs {
		if buf.Len() > 0 && buf.Len()+len(p) > maxChunkChars {
			chunks = append(chunks, Chunk{
				Heading: partHeading(c.Heading, part),
				Content: strings.TrimSpace(buf.String()),
			})
			buf.Reset()
			part++
		}
		if buf.Len() > 0 {
			buf.WriteString("\n\n")
		}
		buf.WriteString(p)
	}
	if buf.Len() > 0 {
		chunks = append(chunks, Chunk{
			Heading: partHeading(c.Heading, part),
			Content: strings.TrimSpace(buf.String()),
		})
	}
	return chunks
}

func partHeading(base string, part int) string {
	if base == "" || part == 1 {
		return base
	}
	return fmt.Sprintf("%s (%d)", base, part)
}

package rhythm

import (
	"unicode"
)

// stripMarks folds a segment the way nostr-adapter.js normalizeSlugSegment
// does: NFD, drop combining marks, then the caller lowercases.
// latinBase holds the precomposed Latin letters. Marks already in the
// string are dropped. Other letters pass through.
func stripMarks(s string) string {
	var b []rune
	for _, r := range s {
		if base, ok := latinBase[r]; ok {
			b = append(b, []rune(base)...)
			continue
		}
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b = append(b, r)
	}
	return string(b)
}

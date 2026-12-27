package portrait

import (
	"strings"
	"unicode"

	"github.com/Ganjali717/aze-saz/backend/internal/search"
)

// The title everybody here has says nothing about the person.
var titles = map[string]bool{"aşıq": true, "aşığ": true, "ashig": true, "ashiq": true, "ашуг": true, "ашыг": true}

// Initials of a person: the first letters of the first two names, «Aşıq» and
// what is in brackets left out. The site does the same
// (frontend/src/lib/initials.ts); initials.cases.json is the test of both.
func Initials(name string) string {
	name, _, _ = strings.Cut(name, "(")
	var all, own []rune
	for _, word := range strings.Fields(name) {
		i := strings.IndexFunc(word, unicode.IsLetter)
		if i < 0 {
			continue
		}
		letter := []rune(search.Upper(word[i:]))[0]
		all = append(all, letter)
		if !titles[strings.Trim(search.Lower(word), "«»\"'.,")] {
			own = append(own, letter)
		}
	}
	if len(own) == 0 {
		own = all
	}
	return string(own[:min(2, len(own))])
}

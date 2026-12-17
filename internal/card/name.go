package card

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// faceSeparator is any spelling of the slashes between face names.
var faceSeparator = regexp.MustCompile(`\s*/+\s*`)

// NameKey reduces a name to the form used for lookups. Names that differ only in
// case, accents, apostrophe style, spacing, or slashes have the same key.
func NameKey(name string) string {
	var b strings.Builder

	for _, r := range norm.NFD.String(name) {
		switch {
		case unicode.Is(unicode.Mn, r): // an accent, split off its letter by NFD
		case r == '‘' || r == '’':
			b.WriteByte('\'')
		case r == '꞉': // the letter in Ratonhnhaké꞉ton, which looks like a colon
			b.WriteByte(':')
		case r == 'æ' || r == 'Æ':
			b.WriteString("ae")
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}

	return strings.Join(strings.Fields(faceSeparator.ReplaceAllString(b.String(), " // ")), " ")
}

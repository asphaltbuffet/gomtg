package deck

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

//go:generate stringer -type=Section,Finish

// Section is the part of a Deck that a card is listed in.
type Section int

// The sections. Cards in a maybeboard, and under headers that are not recognized, are
// not part of the Deck, so the parser drops them.
const (
	SectionMain Section = iota + 1
	SectionCommander
	SectionSideboard
	sectionIgnored
)

// Finish is how a printing is marked in a Decklist.
type Finish int

// The finishes.
const (
	FinishNone Finish = iota + 1
	FinishFoil
	FinishEtched
)

// ErrNoCards reports a Decklist without a single card.
var ErrNoCards = errors.New("no cards found in the decklist")

// Entry is one card line of a Decklist.
type Entry struct {
	Quantity  int
	Name      string // as written; look it up with [card.NameKey] rules
	Set       string // lower case, empty if not given
	Collector string // empty if not given
	Finish    Finish
	Section   Section
	Line      int // starting at 1
}

// Decklist is the text of a Deck, split into its cards.
type Decklist struct {
	Entries []Entry
	Skipped []int // numbers of the lines that could not be read
}

var (
	quantityRE = regexp.MustCompile(`^(\d+)\s*[xX]?\s+(\S.*)$`)
	finishRE   = regexp.MustCompile(`(?i)\s+(\*[fe]\*|#foil|\(foil\))$`)
	printingRE = regexp.MustCompile(`^(.+?)\s+\(([A-Za-z0-9]{2,6})\)(?:\s+(\S+))?$`)
	sbPrefixRE = regexp.MustCompile(`(?i)^SB:\s*(\S.*)$`)
)

// Parse reads a Decklist as exported by Moxfield, Archidekt, Arena, or MTGO.
func Parse(r io.Reader) (*Decklist, error) {
	lines, err := readLines(r)
	if err != nil {
		return nil, fmt.Errorf("reading the decklist: %w", err)
	}

	// Blank lines only divide the sideboard from the main deck in a file without headers.
	hasHeaders := slices.ContainsFunc(lines, func(l string) bool {
		_, ok := header(l)
		return ok
	})

	dl := &Decklist{}
	section := SectionMain

	for i, line := range lines {
		number := i + 1

		switch {
		case line == "":
			if !hasHeaders && section == SectionMain && len(dl.Entries) > 0 {
				section = SectionSideboard
			}

			continue
		case strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#"):
			continue
		}

		if s, ok := header(line); ok {
			section = s
			continue
		}

		lineSection := section
		if m := sbPrefixRE.FindStringSubmatch(line); m != nil {
			lineSection, line = SectionSideboard, m[1]
		}

		e, ok := parseCard(line)
		if !ok {
			dl.Skipped = append(dl.Skipped, number)
			continue
		}

		if lineSection == sectionIgnored {
			continue
		}

		e.Section, e.Line = lineSection, number
		dl.Entries = append(dl.Entries, e)
	}

	if len(dl.Entries) == 0 {
		return nil, ErrNoCards
	}

	return dl, nil
}

// readLines returns the trimmed lines, without a byte order mark.
func readLines(r io.Reader) ([]string, error) {
	var lines []string

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lines = append(lines, strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff")))
	}

	return lines, sc.Err()
}

// header reports whether line starts a section, and which one.
func header(line string) (Section, bool) {
	name := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(line, ":")))

	switch name {
	case "commander", "commanders":
		return SectionCommander, true
	case "deck", "main", "mainboard", "main deck":
		return SectionMain, true
	case "sideboard":
		return SectionSideboard, true
	case "maybeboard", "considering":
		return sectionIgnored, true
	}

	if strings.HasSuffix(line, ":") && !unicode.IsDigit([]rune(line)[0]) {
		return sectionIgnored, true
	}

	return 0, false
}

// parseCard reads a card line such as "4x Sol Ring (C21) 263 *F*".
func parseCard(line string) (Entry, bool) {
	e := Entry{Quantity: 1, Finish: FinishNone}

	if m := quantityRE.FindStringSubmatch(line); m != nil {
		q, err := strconv.Atoi(m[1])
		if err != nil || q < 1 {
			return Entry{}, false
		}

		e.Quantity, line = q, m[2]
	}

	if m := finishRE.FindStringSubmatch(line); m != nil {
		e.Finish = finishOf(m[1])
		line = line[:len(line)-len(m[0])]
	}

	if m := printingRE.FindStringSubmatch(line); m != nil {
		line, e.Set, e.Collector = m[1], strings.ToLower(m[2]), m[3]
	}

	e.Name = strings.TrimSpace(line)

	return e, e.Name != ""
}

func finishOf(mark string) Finish {
	if strings.EqualFold(mark, "*E*") {
		return FinishEtched
	}

	return FinishFoil
}

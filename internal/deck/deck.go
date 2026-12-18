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
	Quantity   int
	Name       string   // as written; look it up with [card.NameKey] rules
	Set        string   // lower case, empty if not given
	Collector  string   // empty if not given
	Categories []string // Archidekt categories, as written; empty if none
	Finish     Finish
	Section    Section
	Line       int // starting at 1
}

// Dropped counts the copies left out under one unrecognized header.
type Dropped struct {
	Header string // without the colon
	Cards  int
}

// Decklist is the text of a Deck, split into its cards.
type Decklist struct {
	Entries []Entry
	Skipped []int // numbers of the lines that could not be read

	// Dropped lists the cards left out under headers that are not recognized.
	Dropped []Dropped

	// BlankSideboard is how many copies a blank line moved into the sideboard.
	BlankSideboard int
}

var (
	quantityRE = regexp.MustCompile(`^(\d+)[xX]?\s+(\S.*)$`)
	finishRE   = regexp.MustCompile(`(?i)\s+(\*[fe]\*|#foil|\(foil\))$`)
	printingRE = regexp.MustCompile(`^(.+?)\s+\(([A-Za-z0-9]{2,6})\)(?:\s+(\S+))?$`)
	sbPrefixRE = regexp.MustCompile(`(?i)^SB:\s*(\S.*)$`)
	// Archidekt ends a line with its categories and tags: "[Ramp,Draw] ^Have,#37d67a^".
	categoryRE = regexp.MustCompile(`\s+(\[[^\]]*\]|\^[^^]*\^)$`)
)

// Parse reads a Decklist as exported by Moxfield, Archidekt, Arena, or MTGO.
func Parse(r io.Reader) (*Decklist, error) {
	lines, err := readLines(r)
	if err != nil {
		return nil, fmt.Errorf("reading the decklist: %w", err)
	}

	p := &parser{
		dl:      &Decklist{},
		section: SectionMain,
		dropped: -1,
		// Blank lines only divide the sideboard from the main deck in a file without headers.
		hasHeaders: slices.ContainsFunc(lines, func(l string) bool {
			_, ok := header(l)
			return ok
		}),
	}

	for i, line := range lines {
		p.line(i+1, line)
	}

	if len(p.dl.Entries) == 0 {
		return nil, ErrNoCards
	}

	return p.dl, nil
}

// parser holds what is known while reading a Decklist line by line.
type parser struct {
	dl         *Decklist
	hasHeaders bool
	section    Section // where the next card goes
	unknown    string  // the unrecognized header that section comes from, if any
	dropped    int     // the place of unknown in dl.Dropped, or -1 before a card was dropped
	blankSplit bool    // a blank line started the sideboard
}

func (p *parser) line(number int, line string) {
	switch {
	case line == "":
		if !p.hasHeaders && p.section == SectionMain && len(p.dl.Entries) > 0 {
			p.section, p.blankSplit = SectionSideboard, true
		}
	case strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#"):
	default:
		if s, ok := header(line); ok {
			p.startSection(s, line)
			return
		}

		p.card(number, line)
	}
}

func (p *parser) startSection(s Section, line string) {
	p.section, p.dropped, p.unknown = s, -1, ""

	if isLabel(line) {
		p.unknown = strings.TrimSpace(strings.TrimSuffix(line, ":"))
	}
}

func (p *parser) card(number int, line string) {
	section, prefixed := p.section, false
	if m := sbPrefixRE.FindStringSubmatch(line); m != nil {
		section, line, prefixed = SectionSideboard, m[1], true
	}

	e, ok := parseCard(line)
	if !ok {
		p.dl.Skipped = append(p.dl.Skipped, number)
		return
	}

	switch {
	case section == sectionIgnored:
		p.drop(e)
		return
	case p.blankSplit && !prefixed && section == SectionSideboard:
		p.dl.BlankSideboard += e.Quantity
	}

	e.Section, e.Line = section, number
	p.dl.Entries = append(p.dl.Entries, e)
}

// drop counts a card that is left out. Only cards under unrecognized headers are
// reported, because a maybeboard is left out on purpose.
func (p *parser) drop(e Entry) {
	if p.unknown == "" {
		return
	}

	if p.dropped < 0 {
		p.dl.Dropped = append(p.dl.Dropped, Dropped{Header: p.unknown})
		p.dropped = len(p.dl.Dropped) - 1
	}

	p.dl.Dropped[p.dropped].Cards += e.Quantity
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

	if isLabel(line) {
		return sectionIgnored, true
	}

	return 0, false
}

// isLabel reports whether line looks like a header of a kind that is not recognized: it
// ends with a colon and does not start with a quantity.
func isLabel(line string) bool {
	return strings.HasSuffix(line, ":") && !unicode.IsDigit([]rune(line)[0])
}

// parseCard reads a card line such as "4x Sol Ring (C21) 263 *F* [Ramp]".
func parseCard(line string) (Entry, bool) {
	e := Entry{Quantity: 1, Finish: FinishNone}

	if m := quantityRE.FindStringSubmatch(line); m != nil {
		q, err := strconv.Atoi(m[1])
		if err != nil || q < 1 {
			return Entry{}, false
		}

		e.Quantity, line = q, m[2]
	}

	for {
		m := categoryRE.FindStringIndex(line)
		if m == nil {
			break
		}

		if text := line[m[0]:]; strings.Contains(text, "[") {
			cats := strings.Split(strings.Trim(strings.TrimSpace(text), "[]"), ",")
			e.Categories = append(trimmed(cats), e.Categories...)
		}

		line = line[:m[0]]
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

// trimmed returns the non-empty names in names, without surrounding space.
func trimmed(names []string) []string {
	var out []string

	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}

	return out
}

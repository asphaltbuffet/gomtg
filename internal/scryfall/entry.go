package scryfall

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/asphaltbuffet/gomtg/internal/card"
	"github.com/asphaltbuffet/gomtg/internal/format"
)

const layoutReversible = "reversible_card"

// Entry is one Printing together with the Card it belongs to.
type Entry struct {
	Card     card.Card
	Printing card.Printing

	// FlavorNames are alternate names printed on this Printing.
	FlavorNames []string

	// Partial reports that Card lacks some rules data, because Scryfall leaves it
	// out of reversible cards. Another entry for the same Card is better.
	Partial bool
}

// face holds the fields that both a card and its faces can have.
type face struct {
	OracleID   string  `json:"oracle_id"`
	Name       string  `json:"name"`
	FlavorName string  `json:"flavor_name"`
	Layout     string  `json:"layout"`
	ManaValue  float64 `json:"cmc"`
	ManaCost   string  `json:"mana_cost"`
	TypeLine   string  `json:"type_line"`
	OracleText string  `json:"oracle_text"`
	Power      string  `json:"power"`
	Toughness  string  `json:"toughness"`
}

// entry is one line of the bulk file. The top level of a card has the same
// fields as a face, which are read into the embedded one.
type entry struct {
	face

	ID              string            `json:"id"`
	Faces           []face            `json:"card_faces"`
	ColorIdentity   []string          `json:"color_identity"`
	ProducedMana    []string          `json:"produced_mana"`
	Keywords        []string          `json:"keywords"`
	GameChanger     bool              `json:"game_changer"`
	Legalities      map[string]string `json:"legalities"`
	Set             string            `json:"set"`
	CollectorNumber string            `json:"collector_number"`
	Released        string            `json:"released_at"`
	BorderColor     string            `json:"border_color"`
	Digital         bool              `json:"digital"`
	Oversized       bool              `json:"oversized"`
	Prices          struct {
		USD       string `json:"usd"`
		USDFoil   string `json:"usd_foil"`
		USDEtched string `json:"usd_etched"`
		EUR       string `json:"eur"`
		EURFoil   string `json:"eur_foil"`
	} `json:"prices"`
}

// isCard reports whether e is a Card, not a token or other object that cannot go
// in a Deck.
func (e *entry) isCard() bool {
	main := e.face
	if e.Layout == layoutReversible && len(e.Faces) > 0 {
		main = e.Faces[0] // says what is printed on both sides, which can be a token
	}

	switch main.Layout {
	case "token", "double_faced_token", "emblem", "art_series", "front_card", "planar", "scheme", "vanguard":
		return false
	}

	// A few of these objects have an ordinary layout.
	kind, _, _ := strings.Cut(main.TypeLine, " ")
	switch kind {
	case "Token", "Card", "Emblem", "Dungeon", "Stickers":
		return false
	}

	return true
}

// convert checks e and turns it into a Card and a Printing.
func (e *entry) convert() (*Entry, error) {
	out := &Entry{Partial: e.Layout == layoutReversible}

	main := e.face
	faces := e.Faces

	if len(faces) == 0 {
		faces = []face{e.face}
	}

	// A reversible card is one Card printed on both sides. Its rules data is on
	// the faces, and only there.
	if out.Partial {
		main = faces[0]
		faces = faces[:1]
	}

	switch {
	case main.OracleID == "" || e.ID == "":
		return nil, errors.New("no ID")
	case main.Name == "":
		return nil, errors.New("no name")
	case e.Set == "" || e.CollectorNumber == "":
		return nil, errors.New("no set or collector number")
	}

	released, err := time.Parse(time.DateOnly, e.Released)
	if err != nil {
		return nil, fmt.Errorf("release date %q is not a date", e.Released)
	}

	legalities, err := e.legalities()
	if err != nil {
		return nil, err
	}

	prices, err := e.prices()
	if err != nil {
		return nil, err
	}

	out.Card = card.Card{
		ID:            main.OracleID,
		Name:          main.Name,
		Layout:        main.Layout,
		ManaValue:     main.ManaValue,
		ColorIdentity: strings.Join(e.ColorIdentity, ""),
		ProducedMana:  strings.Join(e.ProducedMana, ""),
		Keywords:      e.Keywords,
		GameChanger:   e.GameChanger,
		Legalities:    legalities,
	}
	for _, f := range faces {
		out.Card.Faces = append(out.Card.Faces, card.Face{
			Name:      f.Name,
			ManaCost:  f.ManaCost,
			TypeLine:  f.TypeLine,
			RulesText: f.OracleText,
			Power:     f.Power,
			Toughness: f.Toughness,
		})
	}

	out.Printing = card.Printing{
		ID:              e.ID,
		CardID:          main.OracleID,
		Set:             e.Set,
		CollectorNumber: e.CollectorNumber,
		Released:        released,
		BorderColor:     card.ParseBorderColor(e.BorderColor),
		DigitalOnly:     e.Digital,
		Oversized:       e.Oversized,
		Prices:          prices,
	}
	out.FlavorNames = e.flavorNames()

	return out, nil
}

// legalities returns e's status in each supported Format. A missing Format is an
// error: treating it as not legal would turn a change at Scryfall into wrong answers.
func (e *entry) legalities() (map[string]card.Legality, error) {
	out := make(map[string]card.Legality)

	for _, f := range format.Scryfall() {
		key := f.String()

		status, err := card.ParseLegality(e.Legalities[key])
		if err != nil {
			return nil, fmt.Errorf("%w in %s", err, key)
		}
		if status != card.NotLegal {
			out[key] = status
		}
	}

	return out, nil
}

// flavorNames returns the alternate names a player can look the Card up by. Like
// ordinary names, they do not include the back of a double-faced Card.
func (e *entry) flavorNames() []string {
	names := []string{e.FlavorName}

	for i, f := range e.Faces {
		if i == 0 || e.Layout == layoutReversible { // both sides of these are fronts
			names = append(names, f.FlavorName)
		}
	}

	return slices.DeleteFunc(names, func(s string) bool { return s == "" })
}

func (e *entry) prices() (card.Prices, error) {
	var out card.Prices

	for _, p := range []struct {
		text string
		to   **card.Cents
	}{
		{e.Prices.USD, &out.USD},
		{e.Prices.USDFoil, &out.USDFoil},
		{e.Prices.USDEtched, &out.USDEtched},
		{e.Prices.EUR, &out.EUR},
		{e.Prices.EURFoil, &out.EURFoil},
	} {
		if p.text == "" {
			continue
		}

		cents, err := parseCents(p.text)
		if err != nil {
			return card.Prices{}, err
		}
		*p.to = &cents
	}

	return out, nil
}

// parseCents reads a price such as "12.34" without going through a float.
func parseCents(s string) (card.Cents, error) {
	units, fraction, _ := strings.Cut(s, ".")

	const digits = 2
	if len(fraction) != digits {
		return 0, fmt.Errorf("price %q does not have two decimals", s)
	}

	n, err := strconv.ParseUint(units+fraction, 10, 63)
	if err != nil {
		return 0, fmt.Errorf("price %q is not a number", s)
	}

	return card.Cents(n), nil
}

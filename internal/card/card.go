package card

// Legality is a Card's status in one Format.
type Legality string

// The statuses a Card can have. Cards that are not legal have no entry in
// [Card.Legalities], so that status reads as the empty string.
const (
	NotLegal   Legality = ""
	Legal      Legality = "legal"
	Banned     Legality = "banned"
	Restricted Legality = "restricted"
)

// Formats returns the names of the Formats whose legality is known.
func Formats() []string {
	return []string{
		"brawl", "commander", "legacy", "modern", "pauper",
		"pioneer", "standard", "standardbrawl", "vintage",
	}
}

// Card is a distinct Magic card as defined by its rules.
type Card struct {
	ID            string // Scryfall's oracle ID
	Name          string // the full name, such as "Fire // Ice"
	Layout        string // Scryfall's layout, such as "normal" or "modal_dfc"
	ManaValue     float64
	ColorIdentity string // letters from WUBRG, such as "GW"
	ProducedMana  string // letters from WUBRG and C
	Keywords      []string
	GameChanger   bool
	Legalities    map[string]Legality // by Format; Cards that are not legal are left out
	Faces         []Face              // never empty; the front face is first
}

// Face is one face of a Card. A single-faced Card has one.
type Face struct {
	Name      string
	ManaCost  string
	TypeLine  string
	RulesText string
	Power     string // text, because it can be "*"
	Toughness string
}

// Cents is an amount of money in hundredths of a dollar or euro.
type Cents int64

// Prices holds what one Printing costs. A nil price is unknown, not zero.
type Prices struct {
	USD       *Cents
	USDFoil   *Cents
	USDEtched *Cents
	EUR       *Cents
	EURFoil   *Cents
}

// Printing is one published version of a Card.
type Printing struct {
	ID              string // Scryfall's card ID
	CardID          string
	Set             string // the set code, such as "mh2"
	CollectorNumber string // text, because it can be "12a"
	Released        string // a date, such as "2021-06-18"
	BorderColor     string
	DigitalOnly     bool
	Oversized       bool
	Prices          Prices
}

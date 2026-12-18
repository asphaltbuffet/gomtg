package card

import (
	"fmt"
	"strings"
)

//go:generate stringer -type=Role -linecomment

// Role is a job a Card does in a Deck. A Card has zero or more of them.
type Role int

// The Roles, in the order that output lists them.
const (
	RoleRamp         Role = iota + 1 // Ramp
	RoleCardDraw                     // Card Draw
	RoleSpotRemoval                  // Spot Removal
	RoleCounterspell                 // Counterspell
	RoleBoardWipe                    // Board Wipe
	RoleTutor                        // Tutor
	RoleProtection                   // Protection
)

// AllRoles returns every Role in listing order.
func AllRoles() []Role {
	return []Role{
		RoleRamp, RoleCardDraw, RoleSpotRemoval, RoleCounterspell, RoleBoardWipe, RoleTutor, RoleProtection,
	}
}

// ParseRole returns the Role with the given text, as [Role.String] gives it.
func ParseRole(text string) (Role, error) {
	for _, r := range AllRoles() {
		if r.String() == text {
			return r, nil
		}
	}

	return 0, fmt.Errorf("unknown role %q", text)
}

// MarshalText implements [encoding.TextMarshaler], so that JSON shows the text and
// not the number.
func (r Role) MarshalText() ([]byte, error) { return []byte(r.String()), nil }

// categoryRoles are the names that a deck builder gives its categories, in lower case,
// for each Role. A Role's own name always counts too.
var categoryRoles = map[string]Role{
	"draw":          RoleCardDraw,
	"removal":       RoleSpotRemoval,
	"counterspells": RoleCounterspell,
	"sweeper":       RoleBoardWipe,
	"wipe":          RoleBoardWipe,
	"tutors":        RoleTutor,
}

// RoleOfCategory returns the Role that a deck builder's category stands for, ignoring
// case and surrounding space, and false for a category that is not about a Role, such
// as "Anthem" or "Land".
func RoleOfCategory(category string) (Role, bool) {
	name := strings.ToLower(strings.TrimSpace(category))

	if r, ok := categoryRoles[name]; ok {
		return r, true
	}

	for _, r := range AllRoles() {
		if strings.ToLower(r.String()) == name {
			return r, true
		}
	}

	return 0, false
}

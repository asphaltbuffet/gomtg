package render

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
	"github.com/asphaltbuffet/gomtg/internal/styles"
)

// countWidth is the width of the column of counts.
const countWidth = 5

// rolesNote says why the counts do not have to add up to the size of the Deck.
const rolesNote = "A Card can fill several Roles, so these counts can add up to more than the Deck."

// Roles writes res as one line per Role, with its count and its Cards, and then the
// Cards that have no Role.
func Roles(w io.Writer, res *analysis.RolesResult) error {
	st := styles.DefaultStyles()

	width := len("Role")
	for _, rc := range res.Roles {
		width = max(width, len(rc.Role.String()))
	}

	var out strings.Builder

	fmt.Fprintf(&out, "%s  %s\n", st.Key.Render(fmt.Sprintf("%-*s", width, "Role")), st.Key.Render("Cards"))

	for _, rc := range res.Roles {
		fmt.Fprintf(&out, "%s  %*d", st.Value.Render(fmt.Sprintf("%-*s", width, rc.Role)), countWidth, rc.Count)

		if len(rc.Cards) > 0 {
			fmt.Fprintf(&out, "  %s", cardList(rc.Cards))
		}

		out.WriteString("\n")
	}

	fmt.Fprintf(&out, "\n%s\n", rolesNote)

	if len(res.NoRole) > 0 {
		total := 0
		for _, c := range res.NoRole {
			total += c.Quantity
		}

		fmt.Fprintf(&out, "No Role (%d): %s\n", total, cardList(res.NoRole))
	}

	if res.RolelessLands > 0 {
		fmt.Fprintf(&out, "%d Lands with no Role\n", res.RolelessLands)
	}

	if len(res.Commanders) > 0 {
		fmt.Fprintf(&out, "Commanders: %s\n", strings.Join(res.Commanders, ", "))
	}

	if len(res.Unrecognized) > 0 {
		fmt.Fprintf(&out, "Cards found: %d of %d\n", res.Resolved, res.Total)
	}

	if _, err := lipgloss.Fprint(w, out.String()); err != nil {
		return fmt.Errorf("writing roles: %w", err)
	}

	return nil
}

// cardList writes cards as "Name ×N", separated by commas.
func cardList(cards []analysis.RoleCard) string {
	parts := make([]string, len(cards))
	for i, c := range cards {
		parts[i] = fmt.Sprintf("%s ×%d", c.Name, c.Quantity)
	}

	return strings.Join(parts, ", ")
}

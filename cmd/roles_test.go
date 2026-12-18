package cmd

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/app/mocks"
	"github.com/asphaltbuffet/gomtg/internal/apptesting"
)

// rolesDeck has cards that fill a Role, one that does not, 4 Lands, one name that
// no Card has, and a sideboard card that must not count.
const rolesDeck = `1 Cultivate
1 Path to Exile
1 Wrath of God
2 Lightning Bolt
1 Arcane Signet
1 Storm Crow
4 Command Tower
1 Lightnig Bolt

Sideboard
1 Tinybones, Trinket Thief
`

// rolesJSON is the part of the JSON output that the tests read.
type rolesJSON struct {
	Roles []struct {
		Role  string `json:"role"`
		Count int    `json:"count"`
		Cards []struct {
			Name     string `json:"name"`
			Quantity int    `json:"quantity"`
		} `json:"cards"`
	} `json:"roles"`
	NoRole []struct {
		Name string `json:"name"`
	} `json:"no_role"`
	RolelessLands int `json:"roleless_lands"`
	Unrecognized  []struct {
		Name string `json:"name"`
	} `json:"unrecognized"`
}

func runRoles(t *testing.T, source *mocks.MockCardSource, stdin string, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := newRootCmd(source)
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(append([]string{"roles"}, args...))

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

func TestRolesCmd_JSON(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, stderr, err := runRoles(t, source, rolesDeck, "--json", "-")

	require.NoError(t, err)
	assert.Contains(t, stderr, "1 card names not found: Lightnig Bolt (x1)")

	var res rolesJSON
	require.NoError(t, json.Unmarshal([]byte(stdout), &res), "stdout must be one JSON document")

	byRole := map[string][]string{}
	for _, r := range res.Roles {
		for _, c := range r.Cards {
			byRole[r.Role] = append(byRole[r.Role], c.Name)
		}
	}

	assert.Equal(t, []string{"Arcane Signet", "Cultivate"}, byRole["Ramp"])
	assert.Equal(t, []string{"Lightning Bolt", "Path to Exile"}, byRole["Spot Removal"])
	assert.Equal(t, []string{"Wrath of God"}, byRole["Board Wipe"])
	assert.Empty(t, byRole["Tutor"], "Cultivate is not a Tutor")
	require.Len(t, res.Roles, 7)
	assert.Equal(t, "Ramp", res.Roles[0].Role)
	assert.Equal(t, 3, res.Roles[2].Count, "Bolt x2 and Path")
	require.Len(t, res.NoRole, 1)
	assert.Equal(t, "Storm Crow", res.NoRole[0].Name)
	assert.Equal(t, 4, res.RolelessLands)
	require.Len(t, res.Unrecognized, 1)
}

func TestRolesCmd_Table(t *testing.T) {
	source := syncedSource(t, time.Now())

	stdout, _, err := runRoles(t, source, rolesDeck, "-")

	require.NoError(t, err)
	assert.Contains(t, stdout, "Spot Removal")
	assert.Contains(t, stdout, "No Role (1): Storm Crow ×1")
	assert.Contains(t, stdout, "4 Lands with no Role")
	assert.Contains(t, stdout, "can add up to more than the Deck")
}

func TestRolesCmd_DownloadsFirst(t *testing.T) {
	setDefaultConfig(t, "")
	source := mocks.NewMockCardSource(t)
	expectDownload(source, time.Now(), apptesting.BulkFile(t, apptesting.FixtureLines()))

	_, stderr, err := runRoles(t, source, rolesDeck, "--json", "-")

	require.NoError(t, err)
	assert.Contains(t, stderr, "Downloading card data")
}

func TestRolesCmd_HelpSaysWhereRolesComeFrom(t *testing.T) {
	out, _, err := runRoles(t, mocks.NewMockCardSource(t), "", "--help")
	require.NoError(t, err)

	assert.Contains(t, out, "rules text")
	assert.NotContains(t, out, "community tags")
}

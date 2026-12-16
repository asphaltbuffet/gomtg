package cmd

import (
	"bytes"
	"testing"

	"github.com/goccy/go-json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/analysis"
)

// run executes gomtg with args and returns what it wrote to stdout and stderr.
func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	root := NewRootCmd()
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)

	err := root.ExecuteContext(t.Context())

	return stdout.String(), stderr.String(), err
}

func TestOddsCmd_Table(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "3")

	require.NoError(t, err)
	assert.Contains(t, out, "10 cards seen")
	assert.Regexp(t, `Exactly 1\s+│\s+40\.19%`, out)
	assert.Regexp(t, `At least 1\s+│\s+52\.77%`, out)
}

func TestOddsCmd_JSON(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "0",
		"--play", "--at-least", "2", "--mulligans", "1", "--json")
	require.NoError(t, err)

	var got analysis.OddsResult
	require.NoError(t, json.Unmarshal([]byte(out), &got))

	want, err := analysis.Odds(analysis.OddsOptions{
		Size: 60, Copies: 4, AtLeast: 2, Play: true, Mulligans: 1,
	})
	require.NoError(t, err)
	assert.Equal(t, want, &got)
}

func TestOddsCmd_QuietKeepsTheResult(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "60", "--copies", "4", "--turn", "3", "--quiet")

	require.NoError(t, err)
	assert.Contains(t, out, "At least 1")
}

func TestOddsCmd_Errors(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"missing numbers":        {[]string{"--size", "60"}, `"copies", "turn" not set`},
		"more copies than cards": {[]string{"--size", "40", "--copies", "41", "--turn", "1"}, "41 copies"},
		"mulligans after turn 0": {
			[]string{"--size", "60", "--copies", "4", "--turn", "2", "--mulligans", "1"}, "turn must be 0",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setDefaultConfig(t, "")

			out, stderr, err := run(t, append([]string{"odds"}, tt.args...)...)

			require.ErrorContains(t, err, tt.want)
			assert.Contains(t, stderr, tt.want)
			assert.NotContains(t, out+stderr, "Usage:")
		})
	}
}

func TestHelpersWorkWithABadConfigFile(t *testing.T) {
	for _, args := range [][]string{
		{"help", "odds"},
		{"completion", "bash"},
		{"__complete", "od"},
	} {
		t.Run(args[0], func(t *testing.T) {
			setDefaultConfig(t, "format = \n")

			out, _, err := run(t, args...)

			require.NoError(t, err)
			assert.NotEmpty(t, out)
		})
	}
}

// Scripts read these names, so a rename must be deliberate. The whole library is
// seen, which makes every chance exactly 1.
func TestOddsCmd_JSONFieldNames(t *testing.T) {
	setDefaultConfig(t, "")

	out, _, err := run(t, "odds", "--size", "7", "--copies", "7", "--turn", "0",
		"--at-least", "7", "--mulligans", "1", "--json")

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"size": 7,
		"copies": 7,
		"turn": 0,
		"play": false,
		"cards_seen": 7,
		"at_least": 7,
		"exact_chance": 1,
		"at_least_chance": 1,
		"mulligan": {"mulligans": 1, "hands": 2, "chance": 1}
	}`, out)
}

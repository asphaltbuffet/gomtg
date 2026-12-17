package cli_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/cli"
)

func TestAddDeckFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	flags := cli.AddDeckFlags(cmd)

	cmd.SetArgs(
		[]string{"--format", "modern", "--commander", "Thrasios, Triton Hero", "--commander", "Tymna the Weaver"},
	)
	require.NoError(t, cmd.Execute())

	assert.Equal(t, "modern", flags.Format)
	assert.Equal(t, []string{"Thrasios, Triton Hero", "Tymna the Weaver"}, flags.Commanders,
		"a comma in a card name must not split it")
}

func TestAddDeckFlags_DefaultsAreEmpty(t *testing.T) {
	cmd := &cobra.Command{Use: "x", RunE: func(*cobra.Command, []string) error { return nil }}
	flags := cli.AddDeckFlags(cmd)

	cmd.SetArgs(nil)
	require.NoError(t, cmd.Execute())

	assert.Empty(t, flags.Format)
	assert.Empty(t, flags.Commanders)
}

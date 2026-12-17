package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenInput(t *testing.T) {
	file := filepath.Join(t.TempDir(), "deck.txt")
	require.NoError(t, os.WriteFile(file, []byte("from file"), 0o600))

	read := func(t *testing.T, path string, terminal bool) (string, error) {
		t.Helper()

		in, err := openInput(path, strings.NewReader("from stdin"), terminal)
		if err != nil {
			return "", err
		}
		defer in.Close()

		b, err := io.ReadAll(in)
		require.NoError(t, err)

		return string(b), nil
	}

	tests := []struct {
		name     string
		path     string
		terminal bool
		want     string
		wantErr  error
		errText  string
	}{
		{name: "a path is a file", path: file, terminal: true, want: "from file"},
		{name: "a dash is stdin, even on a terminal", path: "-", terminal: true, want: "from stdin"},
		{name: "no path reads piped stdin", want: "from stdin"},
		{name: "no path on a terminal is an error", terminal: true, wantErr: ErrNoInput},
		{name: "a missing file", path: filepath.Join(t.TempDir(), "nope.txt"), errText: "reading decklist"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := read(t, tt.path, tt.terminal)

			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
			case tt.errText != "":
				require.ErrorContains(t, err, tt.errText)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestIsTerminal_ReaderIsNotAFile(t *testing.T) {
	assert.False(t, isTerminal(strings.NewReader("")))
}

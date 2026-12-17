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

	t.Run("a path is a file", func(t *testing.T) {
		got, err := read(t, file, true)
		require.NoError(t, err)
		assert.Equal(t, "from file", got)
	})

	t.Run("a dash is stdin, even on a terminal", func(t *testing.T) {
		got, err := read(t, "-", true)
		require.NoError(t, err)
		assert.Equal(t, "from stdin", got)
	})

	t.Run("no path reads piped stdin", func(t *testing.T) {
		got, err := read(t, "", false)
		require.NoError(t, err)
		assert.Equal(t, "from stdin", got)
	})

	t.Run("no path on a terminal is an error", func(t *testing.T) {
		_, err := read(t, "", true)
		require.ErrorIs(t, err, ErrNoInput)
	})

	t.Run("a missing file", func(t *testing.T) {
		_, err := read(t, filepath.Join(t.TempDir(), "nope.txt"), false)
		require.ErrorContains(t, err, "reading decklist")
	})
}

func TestIsTerminal_ReaderIsNotAFile(t *testing.T) {
	assert.False(t, isTerminal(strings.NewReader("")))
}

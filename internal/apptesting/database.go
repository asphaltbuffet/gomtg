package apptesting

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// DamageDatabase overwrites the last page of the card database at path. Its header
// and details stay readable, so the damage is not obvious.
func DamageDatabase(t *testing.T, path string) {
	t.Helper()

	const pageSize = 4096

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	require.NoError(t, err)
	defer f.Close()

	info, err := f.Stat()
	require.NoError(t, err)
	_, err = f.WriteAt(make([]byte, pageSize), info.Size()-pageSize)
	require.NoError(t, err)
}

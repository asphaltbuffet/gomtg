package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTotal = 3 * mebibyte

// download sends n bytes through p, the first mebibyte on its own.
func download(t *testing.T, p *DownloadProgress, n int) {
	t.Helper()

	p.Start(testTotal)
	for _, part := range []int{mebibyte, n - mebibyte} {
		written, err := p.Write(make([]byte, part))
		require.NoError(t, err)
		assert.Equal(t, part, written)
	}
	p.Stop()
}

func TestDownloadProgress_Lines(t *testing.T) {
	var stdout, stderr bytes.Buffer
	w := NewOutputWriter(&stdout, &stderr, true, false)

	download(t, w.DownloadProgress("card data"), testTotal)

	assert.Equal(t, "Downloading card data (3.0 MiB)\nDownloaded card data\n", stderr.String())
	assert.Empty(t, stdout.String())
}

func TestDownloadProgress_Unfinished(t *testing.T) {
	var stderr bytes.Buffer

	download(t, NewOutputWriter(nil, &stderr, false, false).DownloadProgress("card data"), mebibyte)

	assert.Contains(t, stderr.String(), "Download stopped after 1.0 MiB of 3.0 MiB\n")
}

func TestDownloadProgress_Quiet(t *testing.T) {
	var stderr bytes.Buffer

	download(t, NewOutputWriter(nil, &stderr, false, true).DownloadProgress("card data"), testTotal)

	assert.Empty(t, stderr.String())
}

func TestDownloadProgress_Bar(t *testing.T) {
	for name, n := range map[string]int{
		"unfinished":              mebibyte,
		"complete":                testTotal,
		"more data than promised": 2 * testTotal,
	} {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer

			download(t, &DownloadProgress{out: &stderr, what: "card data", terminal: true}, n)

			assert.Contains(t, stderr.String(), "Downloading card data")
			assert.NotContains(t, stderr.String(), "\n", "the bar stays on one line")
			assert.Regexp(t, `\r *\r$`, stderr.String(), "the bar is wiped at the end")
		})
	}
}

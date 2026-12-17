package scryfall_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

const (
	body  = "the file"
	stall = 50 * time.Millisecond
)

// serve returns a client whose requests are answered by handler.
func serve(t *testing.T, handler http.HandlerFunc) *scryfall.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := scryfall.NewClient("test")
	client.BaseURL = server.URL
	client.StallTimeout = stall

	return client
}

// reply returns a handler that always sends the same answer.
func reply(status int, text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, text)
	}
}

func TestClient_DefaultCards(t *testing.T) {
	client := serve(t, reply(http.StatusOK, `{"data":[
		{"type":"oracle_cards","updated_at":"2026-12-16T22:02:41.237+00:00","jsonl_download_uri":"https://example.com/o"},
		{"type":"default_cards","updated_at":"2026-12-16T22:06:39.315+00:00","jsonl_download_uri":"https://example.com/d",
			"compressed_size":56058885}
	]}`))

	file, err := client.DefaultCards(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "https://example.com/d", file.URL)
	assert.Equal(t, int64(56058885), file.Size)
	assert.WithinDuration(t, time.Date(2026, time.December, 16, 22, 6, 39, 315_000_000, time.UTC), file.UpdatedAt, 0)
}

func TestClient_SaysOnlyWhatProgramItIs(t *testing.T) {
	requests := make(chan *http.Request, 2)
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		requests <- r
		_, _ = fmt.Fprintf(w, `{"data":[{"type":"default_cards","updated_at":"2026-12-16T22:06:39Z",
			"jsonl_download_uri":"http://%s/file"}]}`, r.Host)
	})

	file, err := client.DefaultCards(t.Context())
	require.NoError(t, err)
	download, err := client.Download(t.Context(), file)
	require.NoError(t, err)
	require.NoError(t, download.Close())

	for _, path := range []string{"/bulk-data", "/file"} {
		r := <-requests
		assert.Equal(t, path, r.RequestURI)
		assert.Equal(t, http.Header{
			"User-Agent":      {"gomtg/test"},
			"Accept":          {"*/*"},
			"Accept-Encoding": {"gzip"},
		}, r.Header)
	}
}

func TestClient_BadAnswers(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
		want   string
	}{
		"server error":     {http.StatusServiceUnavailable, "", "503"},
		"not JSON":         {http.StatusOK, "<html>", "reading the list"},
		"no default_cards": {http.StatusOK, `{"data":[{"type":"rulings"}]}`, "no default_cards"},
		"no address": {
			http.StatusOK,
			`{"data":[{"type":"default_cards","updated_at":"2026-12-16T22:06:39Z"}]}`,
			"no download address",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := serve(t, reply(tt.status, tt.body)).DefaultCards(t.Context())

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestClient_GivesUpWhenNothingArrives(t *testing.T) {
	t.Run("before the answer", func(t *testing.T) {
		client := serve(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })

		_, err := client.DefaultCards(t.Context())

		require.ErrorContains(t, err, "no data received for 50ms")
	})

	t.Run("during the download", func(t *testing.T) {
		client := serve(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, body)
			_ = http.NewResponseController(w).Flush()
			<-r.Context().Done()
		})
		download, err := client.Download(t.Context(), scryfall.BulkFile{URL: client.BaseURL})
		require.NoError(t, err)
		defer download.Close()

		_, err = io.Copy(io.Discard, download)

		require.ErrorContains(t, err, "no data received for 50ms")
	})
}

// A reader that is busy storing cards must not look like a stalled download.
func TestClient_SlowReaderIsNotAStall(t *testing.T) {
	client := serve(t, reply(http.StatusOK, body))
	download, err := client.Download(t.Context(), scryfall.BulkFile{URL: client.BaseURL})
	require.NoError(t, err)
	defer download.Close()

	time.Sleep(2 * stall)
	got, err := io.ReadAll(download)

	require.NoError(t, err)
	assert.Equal(t, body, string(got))
}

func TestClient_Canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := serve(t, reply(http.StatusOK, body)).DefaultCards(ctx)

	require.ErrorIs(t, err, context.Canceled)
}

package scryfall_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asphaltbuffet/gomtg/internal/apptesting"
	"github.com/asphaltbuffet/gomtg/internal/scryfall"
)

func TestClient_DefaultCards(t *testing.T) {
	server := apptesting.NewScryfall(t)

	file, err := server.Client().DefaultCards(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "default_cards", file.Type)
	assert.WithinDuration(t, server.UpdatedAt, file.UpdatedAt, 0)
	assert.Positive(t, file.Size)
}

func TestClient_SaysOnlyWhatProgramItIs(t *testing.T) {
	server := apptesting.NewScryfall(t)
	client := server.Client()

	file, err := client.DefaultCards(t.Context())
	require.NoError(t, err)
	body, err := client.Download(t.Context(), file)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	require.Len(t, server.Requests(), 2)
	for _, r := range server.Requests() {
		assert.Equal(t, http.Header{
			"User-Agent":      {"gomtg/test"},
			"Accept":          {"*/*"},
			"Accept-Encoding": {"gzip"},
		}, r.Header)
		assert.Empty(t, r.URL.RawQuery)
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
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()

			client := scryfall.NewClient("test")
			client.BaseURL = server.URL

			_, err := client.DefaultCards(t.Context())

			require.ErrorContains(t, err, tt.want)
		})
	}
}

func TestClient_GivesUpWhenNothingArrives(t *testing.T) {
	t.Run("during the download", func(t *testing.T) {
		server := apptesting.NewScryfall(t)
		server.Stall = true
		client := server.Client()

		file, err := client.DefaultCards(t.Context())
		require.NoError(t, err)
		body, err := client.Download(t.Context(), file)
		require.NoError(t, err)
		defer body.Close()

		_, err = io.Copy(io.Discard, body)

		require.ErrorContains(t, err, "no data received for 200ms")
	})

	t.Run("before the answer", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
		defer server.Close()

		client := scryfall.NewClient("test")
		client.BaseURL = server.URL
		client.StallTimeout = 50 * time.Millisecond

		_, err := client.DefaultCards(t.Context())

		require.ErrorContains(t, err, "no data received for 50ms")
	})
}

// A reader that is busy storing cards must not look like a stalled download.
func TestClient_SlowReaderIsNotAStall(t *testing.T) {
	server := apptesting.NewScryfall(t)
	client := server.Client()
	client.StallTimeout = 50 * time.Millisecond

	file, err := client.DefaultCards(t.Context())
	require.NoError(t, err)
	body, err := client.Download(t.Context(), file)
	require.NoError(t, err)
	defer body.Close()

	time.Sleep(2 * client.StallTimeout)
	n, err := io.Copy(io.Discard, body)

	require.NoError(t, err)
	assert.Equal(t, file.Size, n)
}

func TestClient_Canceled(t *testing.T) {
	server := apptesting.NewScryfall(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := server.Client().DefaultCards(ctx)

	require.ErrorIs(t, err, context.Canceled)
}

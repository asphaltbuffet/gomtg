package apptesting

import (
	"testing"

	"github.com/asphaltbuffet/gomtg/internal/app"
	"github.com/asphaltbuffet/gomtg/internal/config"
)

// OpenApp creates an App instance suitable for use in tests.
// It uses the default config and cannot download anything; extend as needed when the App gains real dependencies.
func OpenApp(t *testing.T) *app.App {
	t.Helper()

	cfg := config.GetDefaults()

	a, err := app.New(cfg, nil)
	if err != nil {
		t.Fatalf("apptesting.OpenApp: %v", err)
	}

	return a
}

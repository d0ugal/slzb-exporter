package config

import "testing"

// A setting that cannot be used must stop the exporter with an error, not be
// replaced by a default, fail on every request or panic later.
func TestLoadConfigRejectsUnusableSettings(t *testing.T) {
	tests := []struct{ name, variable, value string }{
		{"interval without a unit", "SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL", "30"},
		{"zero interval", "SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL", "0s"},
		{"negative interval", "SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL", "-1s"},
		{"port that is not a number", "SLZB_EXPORTER_SERVER_PORT", "91l0"},
		{"port out of range", "SLZB_EXPORTER_SERVER_PORT", "70000"},
		{"address without a scheme", "SLZB_EXPORTER_SLZB_API_URL", "192.0.2.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.variable, tt.value)

			if _, err := LoadConfig(); err == nil {
				t.Errorf("%s=%q was accepted", tt.variable, tt.value)
			}
		})
	}
}

package metrics

import (
	"testing"

	promexporter_metrics "github.com/d0ugal/promexporter/metrics"
)

// TestPublishedNames pins the names that follow the removal of metrics which
// duplicated another or reported something the exporter never measured.
func TestPublishedNames(t *testing.T) {
	base := promexporter_metrics.NewRegistry("slzb-names-test")
	NewSLZBRegistry(base)

	names := map[string]bool{}
	for _, info := range base.GetMetricsInfo() {
		names[info.Name] = true
	}

	for _, want := range []string{"slzb_last_collection_timestamp_seconds", "slzb_device_heap_free_ratio"} {
		if !names[want] {
			t.Errorf("%s is not registered", want)
		}
	}

	for _, gone := range []string{
		"slzb_device_connected", "slzb_firmware_last_check_timestamp", "slzb_config_backup_status",
		"slzb_last_collection_timestamp", "slzb_device_heap_ratio",
	} {
		if names[gone] {
			t.Errorf("%s is still registered", gone)
		}
	}
}

package collectors

import (
	"testing"

	promexporter_metrics "github.com/d0ugal/promexporter/metrics"
	"github.com/d0ugal/slzb-exporter/internal/metrics"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// The network series carry addresses as labels, so switching link or changing
// address must not leave the old series reporting connected.
func TestNetworkMetrics_DropPreviousSeries(t *testing.T) {
	m := metrics.NewSLZBRegistry(promexporter_metrics.NewRegistry("slzb-network-test"))
	sc := &SLZBCollector{metrics: m}

	sc.updateDeviceNetworkMetrics("dev", map[string]string{"ethConnection": "Connected", "ethIp": "192.0.2.1"})
	sc.updateDeviceNetworkMetrics("dev", map[string]string{
		"wifiSsid": "net", "wifiIp": "192.0.2.2", "wifiConnected": "1",
	})

	if n := testutil.CollectAndCount(m.SLZBEthernetConnected); n != 1 {
		t.Errorf("ethernet series = %d, want 1", n)
	}

	if n := testutil.CollectAndCount(m.SLZBWifiConnected); n != 1 {
		t.Errorf("wifi series = %d, want 1", n)
	}
}

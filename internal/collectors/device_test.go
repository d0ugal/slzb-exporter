package collectors

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/d0ugal/promexporter/app"
	promexporter_metrics "github.com/d0ugal/promexporter/metrics"
	"github.com/d0ugal/slzb-exporter/internal/config"
	"github.com/d0ugal/slzb-exporter/internal/metrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
)

// fakeDevice serves the respValuesArr header as an SLZB-06 does. An empty header
// value makes it answer with an error.
func fakeDevice(t *testing.T, values *string) *SLZBCollector {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if *values == "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if r.URL.Query().Get("action") == "0" {
			w.Header()["respValuesArr"] = []string{*values}
			return
		}

		_, _ = w.Write([]byte(`{"files":[{"filename":"configEther.json","size":36}]}`))
	}))
	t.Cleanup(srv.Close)

	cfg := &config.Config{}
	cfg.SLZB.APIURL = srv.URL

	return NewSLZBCollector(cfg, metrics.NewSLZBRegistry(promexporter_metrics.NewRegistry("slzb-device-test")), app.New("test"))
}

const onZigbee = `{"VERSION":"1.0","connectedSocketStatus":"Yes, 2 connections","connectedSocket":"2 d 01:39:07",` +
	`"operationalMode":"Zigbee-to-Ethernet","ethConnection":"Connected","espHeapFree":"224","espHeapSize":"296",` +
	`"deviceTemp":"34.22","uptime":"16 d 13:20:11","wifiConnected":"Not connected","wifiRssi":"Off"}`

const onThread = `{"VERSION":"2.0","operationalMode":"Thread","ethConnection":"Disconnected",` +
	`"wifiConnected":"Connected","wifiSsid":"net","wifiRssi":"-60"}`

func TestDeviceValues(t *testing.T) {
	values := onZigbee
	sc := fakeDevice(t, &values)
	m, id := sc.metrics, sc.deviceID

	check := func(name string, got, want float64) {
		t.Helper()

		if got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}

	sc.collectMetrics(context.Background())
	check("heap free bytes", testutil.ToFloat64(m.SLZBHeapFree.WithLabelValues(id)), 224*1024)
	check("heap size bytes", testutil.ToFloat64(m.SLZBHeapSize.WithLabelValues(id)), 296*1024)
	check("socket connections", testutil.ToFloat64(m.SLZBSocketConnections.WithLabelValues(id)), 2)
	check("wifi RSSI series while on ethernet", float64(testutil.CollectAndCount(m.SLZBWifiRSSI)), 0)

	values = onThread

	sc.collectMetrics(context.Background())
	check("socket connected after disconnect", testutil.ToFloat64(m.SLZBSocketConnected.WithLabelValues(id)), 0)
	check("socket uptime series after disconnect", float64(testutil.CollectAndCount(m.SLZBSocketUptime)), 0)
	check("mode series", float64(testutil.CollectAndCount(m.SLZBDeviceMode)), 1)
	check("firmware series", float64(testutil.CollectAndCount(m.SLZBFirmwareCurrentVersion)), 1)
	check("wifi connected", testutil.ToFloat64(m.SLZBWifiConnected.WithLabelValues(id, "net", "unknown", "unknown", "unknown", "unknown")), 1)
	check("wifi RSSI", testutil.ToFloat64(m.SLZBWifiRSSI.WithLabelValues(id)), -60)

	values = ""

	sc.collectMetrics(context.Background())
	check("reachable", testutil.ToFloat64(m.SLZBDeviceReachable.WithLabelValues(id)), 0)
	check("uptime series while unreachable", float64(testutil.CollectAndCount(m.SLZBUptime)+
		testutil.CollectAndCount(m.SLZBDeviceMode)+testutil.CollectAndCount(m.SLZBWifiRSSI)), 0)
	check("timeouts counted for an HTTP error", float64(testutil.CollectAndCount(m.SLZBAPITimeoutErrorsTotal)), 0)
}

// A device that answers without the data must not keep showing its old values.
func TestDeviceWithoutData(t *testing.T) {
	values := onZigbee
	sc := fakeDevice(t, &values)
	m, id := sc.metrics, sc.deviceID

	sc.collectMetrics(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(srv.Close)

	sc.config.SLZB.APIURL = srv.URL
	sc.collectMetrics(context.Background())

	if got := testutil.ToFloat64(m.SLZBDeviceReachable.WithLabelValues(id)); got != 0 {
		t.Errorf("reachable = %v, want 0", got)
	}

	if n := testutil.CollectAndCount(m.SLZBDeviceTemp); n != 0 {
		t.Errorf("temperature series = %d, want 0", n)
	}
}

// The device reports neither a DNS server nor a build date.
func TestNoInventedLabels(t *testing.T) {
	values := strings.Replace(onZigbee, `"uptime"`, `"ethGate":"192.0.2.1","ethSpd":"unknown","uptime"`, 1)
	sc := fakeDevice(t, &values)
	sc.collectMetrics(context.Background())

	for name, metric := range map[string]prometheus.Collector{
		"ethernet": sc.metrics.SLZBEthernetConnected,
		"wifi":     sc.metrics.SLZBWifiConnected,
		"firmware": sc.metrics.SLZBFirmwareCurrentVersion,
	} {
		ch := make(chan prometheus.Metric, 10)
		metric.Collect(ch)
		close(ch)

		for series := range ch {
			var out dto.Metric
			if err := series.Write(&out); err != nil {
				t.Fatal(err)
			}

			for _, label := range out.GetLabel() {
				if label.GetName() == "dns_server" || label.GetName() == "build_date" {
					t.Errorf("%s has the invented label %s=%q", name, label.GetName(), label.GetValue())
				}

				if label.GetName() == "speed_mbps" && label.GetValue() != "unknown" {
					t.Errorf("speed = %q for an unreadable value, want unknown", label.GetValue())
				}
			}
		}
	}
}

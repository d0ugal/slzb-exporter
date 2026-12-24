# SLZB-06 Prometheus Exporter

A Prometheus exporter for SLZB-06 Zigbee 3.0 PoE Ethernet USB Adapters.

**Image**: `ghcr.io/d0ugal/slzb-exporter:v2.16.74`

## Metrics

| Metric | Type | Labels | Description |
| --- | --- | --- | --- |
| `slzb_device_connected` | gauge | `device` | SLZB device connection status (1=connected, 0=disconnected) |
| `slzb_device_temperature_celsius` | gauge | `device` | SLZB device temperature in degrees Celsius |
| `slzb_device_uptime_seconds` | gauge | `device` | SLZB device uptime in seconds since last boot |
| `slzb_socket_uptime_seconds` | gauge | `device` | SLZB socket connection uptime in seconds since connection established |
| `slzb_socket_connected` | gauge | `device`, `connections` | SLZB socket connection status (1=connected, 0=disconnected) |
| `slzb_device_operational_mode` | gauge | `device`, `mode` | SLZB device operational mode (1=active, 0=inactive) with mode label |
| `slzb_device_heap_free_bytes` | gauge | `device` | SLZB device free heap memory in bytes |
| `slzb_device_heap_size_bytes` | gauge | `device` | SLZB device total heap memory in bytes |
| `slzb_device_heap_ratio` | gauge | `device` | SLZB device heap usage ratio as percentage (free heap / total heap * 100) |
| `slzb_device_ethernet_connected` | gauge | `device`, `ip_address`, `mac_address`, `gateway`, `subnet_mask`, `dns_server`, `speed_mbps` | SLZB device Ethernet connection status (1=connected, 0=disconnected) |
| `slzb_device_wifi_connected` | gauge | `device`, `ssid`, `ip_address`, `mac_address`, `gateway`, `subnet_mask`, `dns_server` | SLZB device WiFi connection status (1=connected, 0=disconnected) |
| `slzb_device_wifi_rssi_dbm` | gauge | `device` | SLZB device WiFi signal strength in dBm |
| `slzb_http_requests_total` | counter | `device`, `action`, `status` | Total number of HTTP requests made by exporter to SLZB device API |
| `slzb_http_errors_total` | counter | `device`, `action`, `error_type` | Total number of HTTP errors when making requests to SLZB device API |
| `slzb_device_reachable` | gauge | `device` | SLZB device reachability status (1=reachable, 0=unreachable) |
| `slzb_last_collection_timestamp` | gauge | `device` | Unix timestamp of the last successful collection from SLZB device |
| `slzb_collection_errors_total` | counter | `device`, `error_type` | Total number of collection errors for SLZB device by error type |
| `slzb_firmware_current_version` | gauge | `device`, `version`, `build_date` | Current firmware version (always 1, used for joining with labels) |
| `slzb_firmware_update_available` | gauge | `device`, `available_version` | Firmware update availability (1=available, 0=not_available) |
| `slzb_firmware_last_check_timestamp` | gauge | `device` | Unix timestamp of last firmware check |
| `slzb_config_backup_status` | gauge | `device`, `backup_type` | Status of the last configuration backup (1=success, 0=failure) |
| `slzb_config_last_backup_timestamp` | gauge | `device`, `backup_type` | Unix timestamp of the last successful configuration backup |
| `slzb_config_files` | gauge | `device`, `file_type` | Number of configuration files on the device |
| `slzb_api_response_time_seconds` | histogram | `device`, `action` | Histogram of API response times in seconds |
| `slzb_api_timeout_errors_total` | counter | `device`, `action` | Total number of API timeout errors when making requests to SLZB device |
| `slzb_collection_duration_seconds` | histogram | `device` | Histogram of collection duration in seconds |

### Endpoints
- `GET /`: HTML dashboard with device status and metrics information
- `GET /metrics`: Prometheus metrics endpoint
- `GET /health`: Health check endpoint

## Quick Start

### Docker Compose

```yaml
version: '3.8'
services:
  slzb-exporter:
    image: ghcr.io/d0ugal/slzb-exporter:v2.16.74
    ports:
      - "9110:9110"
    environment:
      - SLZB_EXPORTER_SLZB_API_URL=http://your-slzb-device.local
    restart: unless-stopped
```

1. Update the SLZB device URL in the environment variables
2. Run: `docker-compose up -d`
3. Access metrics: `curl http://localhost:9110/metrics`

## Configuration

The exporter is configured via environment variables:

### Environment Variables

- `SLZB_EXPORTER_SLZB_API_URL` - Base URL of the SLZB-06 device (default: http://slzb-device.local)
- `SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL` - Collection interval (default: 10s)
- `SLZB_EXPORTER_SERVER_HOST` - Server host (default: 0.0.0.0)
- `SLZB_EXPORTER_SERVER_PORT` - Server port (default: 9110)
- `SLZB_EXPORTER_LOG_LEVEL` - Log level: debug, info, warn, error (default: info)
- `SLZB_EXPORTER_LOG_FORMAT` - Log format: json, text (default: json)

### Example Configuration

```bash
# Basic configuration
export SLZB_EXPORTER_SLZB_API_URL="http://192.168.1.100"
export SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL="60s"

# Advanced configuration
export SLZB_EXPORTER_SERVER_HOST="0.0.0.0"
export SLZB_EXPORTER_SERVER_PORT="9110"
export SLZB_EXPORTER_LOG_LEVEL="info"
export SLZB_EXPORTER_LOG_FORMAT="json"
```

## Deployment

### Docker Compose (Environment Variables)

```yaml
version: '3.8'
services:
  slzb-exporter:
    image: ghcr.io/d0ugal/slzb-exporter:v2.16.74
    ports:
      - "9110:9110"
    environment:
      - SLZB_EXPORTER_SLZB_API_URL=http://192.168.1.100
      - SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL=60s
    restart: unless-stopped
```

### Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: slzb-exporter
spec:
  replicas: 1
  selector:
    matchLabels:
      app: slzb-exporter
  template:
    metadata:
      labels:
        app: slzb-exporter
    spec:
      containers:
      - name: slzb-exporter
        image: ghcr.io/d0ugal/slzb-exporter:v2.16.74
        ports:
        - containerPort: 9110
        env:
        - name: SLZB_EXPORTER_SLZB_API_URL
          value: "http://192.168.1.100"
        - name: SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL
          value: "60s"
```

## Prometheus Integration

Add to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'slzb-exporter'
    static_configs:
      - targets: ['slzb-exporter:9110']
    scrape_interval: 30s
```

## Example PromQL Queries

### Device Health
```promql
# Device reachability
slzb_device_reachable

# Device temperature
slzb_device_temperature_celsius

# Heap memory usage
slzb_device_heap_ratio
```

## Grafana Dashboard

![SLZB Exporter dashboard](dashboards/slzb-exporter.png)

An example dashboard is in [`dashboards/slzb-exporter.json`](dashboards/slzb-exporter.json). In Grafana, go to **Dashboards > New > Import**, upload the file and choose your Prometheus-compatible data source. The `job` variable is filled in from your scrape configuration.

## Development

### Building

```bash
make build
```

### Testing

```bash
make test
```

### Linting

```bash
make lint
```

## License

This project is licensed under the MIT License.
package ports

import "context"

// ConfigProvider defines the port for fetching configuration values.
type ConfigProvider interface {
	GetString(key string) string
	Require(keys ...string)
}

// TelemetryService defines the port for managing the telemetry lifecycle.
type TelemetryService interface {
	Shutdown(ctx context.Context) error
}

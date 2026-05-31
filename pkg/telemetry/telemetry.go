package telemetry

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/alanfranciscos/lgtm-observability-sdk-go/internal/adapters"
	"github.com/alanfranciscos/lgtm-observability-sdk-go/internal/core"
	"github.com/alanfranciscos/lgtm-observability-sdk-go/internal/core/ports"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/trace"
)

var (
	globalTelemetry ports.TelemetryService
	configProvider  ports.ConfigProvider
)

func init() {
	configProvider = adapters.NewEnvConfigProvider()
}

// Init initializes the telemetry SDK. It will panic if mandatory env vars are missing.
func Init(ctx context.Context) error {
	configProvider.Require("OTEL_SERVICE_NAME", "OTEL_EXPORTER_OTLP_ENDPOINT")

	serviceName := configProvider.GetString("OTEL_SERVICE_NAME")
	endpoint := configProvider.GetString("OTEL_EXPORTER_OTLP_ENDPOINT")

	var err error
	globalTelemetry, err = adapters.NewOTelTelemetryService(ctx, serviceName, endpoint)
	if err != nil {
		return fmt.Errorf("failed to initialize OTel telemetry: %w", err)
	}

	return nil
}

// Shutdown flushes pending telemetry data.
func Shutdown(ctx context.Context) error {
	if globalTelemetry != nil {
		return globalTelemetry.Shutdown(ctx)
	}
	return nil
}

// Info logs a message with INFO severity.
func Info(ctx context.Context, message string, attrs ...log.KeyValue) {
	Log(ctx, message, log.SeverityInfo, attrs...)
}

// Warn logs a message with WARN severity.
func Warn(ctx context.Context, message string, attrs ...log.KeyValue) {
	Log(ctx, message, log.SeverityWarn, attrs...)
}

// Error logs a message with ERROR severity.
func Error(ctx context.Context, message string, attrs ...log.KeyValue) {
	Log(ctx, message, log.SeverityError, attrs...)
}

// Fatal logs a message with FATAL severity.
func Fatal(ctx context.Context, message string, attrs ...log.KeyValue) {
	Log(ctx, message, log.SeverityFatal, attrs...)
}

// Log emits a structured log record to the OTLP log exporter using the CanonicalLog structure.
func Log(ctx context.Context, message string, severity log.Severity, attrs ...log.KeyValue) {
	span := trace.SpanFromContext(ctx)
	
	clog := core.CanonicalLog{
		Timestamp: time.Now(),
		TraceID:   span.SpanContext().TraceID().String(),
		SpanID:    span.SpanContext().SpanID().String(),
		Message:   message,
		Service:   configProvider.GetString("OTEL_SERVICE_NAME"),
	}

	// If TraceID is all zeros, it means no active span, so we omit it
	if clog.TraceID == "00000000000000000000000000000000" {
		clog.TraceID = ""
		clog.SpanID = ""
	}

	// Convert CanonicalLog to a map to merge attributes
	logMap := make(map[string]interface{})
	clogJSON, _ := json.Marshal(clog)
	json.Unmarshal(clogJSON, &logMap)

	// Merge attributes into the map
	for _, attr := range attrs {
		logMap[attr.Key] = valueToInterface(attr.Value)
	}

	logBody, _ := json.Marshal(logMap)

	provider := global.GetLoggerProvider()
	logger := provider.Logger("lgtm-sdk")
	
	record := log.Record{}
	record.SetTimestamp(clog.Timestamp)
	record.SetBody(log.StringValue(string(logBody)))
	record.SetSeverity(severity)
	record.AddAttributes(attrs...)
	
	logger.Emit(ctx, record)

	// Fallback stdout for debugging
	fmt.Println(string(logBody))
}

// LogCanonical emits a full CanonicalLog record.
func LogCanonical(ctx context.Context, clog core.CanonicalLog, severity log.Severity, attrs ...log.KeyValue) {
	if clog.Timestamp.IsZero() {
		clog.Timestamp = time.Now()
	}
	
	if clog.Service == "" {
		clog.Service = configProvider.GetString("OTEL_SERVICE_NAME")
	}

	// Convert CanonicalLog to a map to merge attributes
	logMap := make(map[string]interface{})
	clogJSON, _ := json.Marshal(clog)
	json.Unmarshal(clogJSON, &logMap)

	// Merge attributes into the map
	for _, attr := range attrs {
		logMap[attr.Key] = valueToInterface(attr.Value)
	}

	logBody, _ := json.Marshal(logMap)

	provider := global.GetLoggerProvider()
	logger := provider.Logger("lgtm-sdk")
	
	record := log.Record{}
	record.SetTimestamp(clog.Timestamp)
	record.SetBody(log.StringValue(string(logBody)))
	record.SetSeverity(severity)
	record.AddAttributes(attrs...)
	
	logger.Emit(ctx, record)

	// Fallback stdout for debugging
	fmt.Println(string(logBody))
}

func valueToInterface(v log.Value) interface{} {
	switch v.Kind() {
	case log.KindString:
		return v.AsString()
	case log.KindInt64:
		return v.AsInt64()
	case log.KindFloat64:
		return v.AsFloat64()
	case log.KindBool:
		return v.AsBool()
	case log.KindBytes:
		return v.AsBytes()
	default:
		return v.AsString()
	}
}

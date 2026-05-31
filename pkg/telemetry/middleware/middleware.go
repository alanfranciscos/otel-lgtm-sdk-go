package middleware

import (
	"time"

	"github.com/alanfranciscos/otel-lgtm-sdk-go/internal/core"
	"github.com/alanfranciscos/otel-lgtm-sdk-go/pkg/telemetry"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// GinMiddleware returns a Gin middleware for OpenTelemetry instrumentation and canonical logging.
func GinMiddleware(serviceName string) gin.HandlerFunc {
	tracer := otel.Tracer("lgtm-sdk-gin")

	return func(c *gin.Context) {
		start := time.Now()
		
		// Extract incoming context (for distributed tracing)
		ctx := otel.GetTextMapPropagator().Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		
		// Start span
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		
		ctx, span := tracer.Start(ctx, path, 
			trace.WithAttributes(
				attribute.String("http.method", c.Request.Method),
				attribute.String("http.path", path),
				attribute.String("service.name", serviceName),
			),
			trace.WithSpanKind(trace.SpanKindServer),
		)
		defer span.End()

		// Inject span into request context
		c.Request = c.Request.WithContext(ctx)

		// Log start of request
		telemetry.Info(ctx, "iniciando a rota",
			log.String("http.method", c.Request.Method),
			log.String("http.path", path),
		)

		// Process request
		c.Next()

		// After request processing
		latency := time.Since(start)
		
		// Sanitize query params
		sanitizedQuery := core.SanitizeQueryParams(c.Request.URL.Query())
		
		clog := core.CanonicalLog{
			Timestamp:   start,
			TraceID:     span.SpanContext().TraceID().String(),
			SpanID:      span.SpanContext().SpanID().String(),
			Message:     "[CANONICAL]",
			HTTPMethod:  c.Request.Method,
			HTTPPath:    path,
			HTTPStatus:  c.Writer.Status(),
			QueryParams: sanitizedQuery.Encode(),
			LatencyMs:   latency.Milliseconds(),
			Service:     serviceName,
		}

		// Tail-based sampling logic
		hasErrors := len(c.Errors) > 0
		severity := log.SeverityInfo
		if clog.HTTPStatus >= 500 || hasErrors {
			severity = log.SeverityError
			span.SetAttributes(attribute.Bool("error", true))
			span.SetAttributes(attribute.Int("sampling.priority", 1))
			
			// Capture gin errors
			for _, e := range c.Errors {
				clog.Errors = append(clog.Errors, e.Error())
			}
			clog.TruncateErrors()
		}

		// Emit canonical log to OTLP and stdout
		telemetry.LogCanonical(ctx, clog, severity, 
			log.String("http.method", clog.HTTPMethod),
			log.String("http.path", clog.HTTPPath),
			log.Int("http.status", clog.HTTPStatus),
		)
	}
}

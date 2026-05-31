package core

import (
	"time"
)

// CanonicalLog represents the structured log for each request or manual event.
type CanonicalLog struct {
	Timestamp       time.Time `json:"timestamp"`
	TraceID         string    `json:"trace_id,omitempty"`
	SpanID          string    `json:"span_id,omitempty"`
	Message         string    `json:"message,omitempty"`
	HTTPMethod      string    `json:"http_method,omitempty"`
	HTTPPath        string    `json:"http_path,omitempty"`
	HTTPStatus      int       `json:"http_status,omitempty"`
	QueryParams     string    `json:"query_params,omitempty"`
	LatencyMs       int64     `json:"latency_ms,omitempty"`
	Service         string    `json:"service,omitempty"`
	Errors          []string  `json:"errors,omitempty"`
	ContextBoundary string    `json:"context_boundary,omitempty"`
}

// TruncateErrors limits the errors array to the first 2 and last 2 items.
func (c *CanonicalLog) TruncateErrors() {
	if len(c.Errors) <= 4 {
		return
	}
	
	newErrors := make([]string, 0, 4)
	newErrors = append(newErrors, c.Errors[:2]...)
	newErrors = append(newErrors, c.Errors[len(c.Errors)-2:]...)
	c.Errors = newErrors
}

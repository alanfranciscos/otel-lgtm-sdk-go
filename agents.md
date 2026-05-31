# OTel Collector Configuration Guide

This SDK is designed to work with the `grafana/otel-lgtm` stack.

## Recommended Collector Setup

If you are using a custom OpenTelemetry Collector, ensure the following receivers and exporters are configured:

### Receivers
The SDK exports data via **OTLP gRPC**.
```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
```

### Batching (Recommended)
While the SDK implements internal batching, the collector should also batch data before exporting to Loki/Tempo/Prometheus.
```yaml
processors:
  batch:
    timeout: 5s
    send_batch_size: 1024
```

### Tail-based Sampling (Tempo)
To ensure that all traces marked by the SDK with `sampling.priority=1` are retained in Tempo:
```yaml
# In your Tempo configuration (or OTel Collector if using advanced sampling)
sampling:
  policy:
    - name: keep-errors
      type: string_attribute
      string_attribute:
        key: sampling.priority
        values:
          - "1"
```

## Infrastructure Reference
For a complete local testing environment, refer to the [grafana-monitoring](https://github.com/alanfranciscos/grafana-monitoring) repository.

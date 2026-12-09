# eco-logistics-analytics-engine

A small, deterministic Go library for fleet-level logistics analytics. It calculates usable capacity, utilization, shipment costs, and on-time delivery rates from validated shipment records, without a database or external service.

## Metrics and units

`analyticsengine.Analyze` accepts one record per shipment. Capacity and load use the same caller-defined units; costs are integer cents. Each shipment must have a unique non-empty ID, positive capacity, load between zero and capacity, and non-negative cost.

The result includes shipment/on-time/late counts, total capacity and load, unused capacity, capacity utilization (0?1), total and average cost in cents, and on-time rate (0?1). An empty input returns zero metrics. Invalid input, duplicate IDs, and integer-total overflow return errors instead of partial metrics. Integer accumulation and derived ratios make the result reproducible regardless of record ordering.

## Run the demo

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project layout

- `internal/analyticsengine`: validated domain types and deterministic aggregation
- `cmd/demo`: offline example with representative shipment records
- `docs/architecture.md`: metric definitions and design decisions
- `docs/index.html`: static GitHub Pages overview (served from `main` / `docs`)

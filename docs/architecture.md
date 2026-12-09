# Logistics analytics architecture

## Domain flow

The package accepts an in-memory slice of shipment facts and returns one aggregate value. Each record contains an ID, capacity, load, cost in cents, and an on-time flag. The API validates the complete input before returning metrics; invalid records, repeated IDs, or overflowing integer totals fail with sentinel errors. It has no I/O, clock, random source, or mutable global state.

## Metric definitions

- **Capacity and load:** sum of per-shipment capacity and load in the same caller-selected unit.
- **Unused capacity:** total capacity minus total load.
- **Capacity utilization:** total load divided by total capacity, in `[0, 1]` (zero for empty input).
- **Cost:** integer-cent total and arithmetic mean per shipment.
- **On-time performance:** on-time and late shipment counts, plus on-time count divided by shipment count (zero for empty input).

Integer values are accumulated with overflow checks; ratios are computed once from totals. Thus reordering input rows cannot change the result. Shipment ID uniqueness makes each operational shipment contribute exactly once.

## Structure

`internal/analyticsengine` owns validation and aggregation. `cmd/demo` illustrates the public API with static data. Unit tests cover expected metric values, row-order independence, empty input, validation, duplicate IDs, and overflow. The Pages site is static content in `docs/`, published by GitHub's legacy Pages source configured as `main` / `docs`; the Pages workflow checks that the landing page is present.

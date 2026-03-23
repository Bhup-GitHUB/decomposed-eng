# ETA Engine

A small Go prototype that simulates a decomposed ETA engine for food delivery. It computes assignment, first mile, restaurant wait time, and last mile using simple weighted formulas and exposes the result over HTTP.

## Stack

- Go
- net/http
- encoding/json
- standard library only

## Structure

```text
.
├── cmd/
│   └── main.go
├── internal/
│   ├── api/
│   │   └── handler.go
│   ├── eta/
│   │   ├── assignment.go
│   │   ├── bump.go
│   │   ├── firstmile.go
│   │   ├── lastmile.go
│   │   ├── stitcher.go
│   │   └── waittime.go
│   └── models/
│       └── types.go
├── go.mod
└── README.md
```

## Run

```bash
go run ./cmd/main.go
```

Server starts on `http://localhost:8080`.

## API

### POST /eta

```bash
curl -X POST http://localhost:8080/eta \
  -H 'Content-Type: application/json' \
  -d '{
    "order_id": "ORD_8821",
    "available_execs": 3,
    "active_orders_in_zone": 8,
    "time_of_day": 13.0,
    "exec_distance_km": 1.4,
    "traffic_factor": 1.8,
    "avg_prep_time_min": 12.0,
    "queue_depth": 6,
    "stress_signal": 0.7,
    "delivery_distance_km": 2.1,
    "has_junction_penalty": true
  }'
```

Example response:

```json
{
  "order_id": "ORD_8821",
  "assignment": 9,
  "first_mile": 7.56,
  "wait_time": 26.6,
  "last_mile": 19.34,
  "total": 63
}
```

### POST /eta/bump

```bash
curl -X POST http://localhost:8080/eta/bump \
  -H 'Content-Type: application/json' \
  -d '{
    "order_context": {
      "order_id": "ORD_8821",
      "available_execs": 3,
      "active_orders_in_zone": 8,
      "time_of_day": 13.0,
      "exec_distance_km": 1.4,
      "traffic_factor": 1.8,
      "avg_prep_time_min": 12.0,
      "queue_depth": 6,
      "stress_signal": 0.7,
      "delivery_distance_km": 2.1,
      "has_junction_penalty": true
    },
    "original_eta": {
      "order_id": "ORD_8821",
      "assignment": 9,
      "first_mile": 7.56,
      "wait_time": 26.6,
      "last_mile": 19.34,
      "total": 63
    },
    "updated_signals": {
      "new_traffic_factor": 2.4,
      "new_stress_signal": 0.95
    }
  }'
```

Example no-bump response:

```json
{
  "bump": false
}
```

Example bump response:

```json
{
  "order_id": "ORD_8821",
  "original_eta": 63,
  "revised_eta": 71,
  "delta": 8,
  "trigger_leg": "last_mile",
  "trigger_reason": "traffic_divergence"
}
```

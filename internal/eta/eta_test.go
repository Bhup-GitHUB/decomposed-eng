package eta_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"eta-engine/internal/api"
	"eta-engine/internal/eta"
	"eta-engine/internal/models"
)

func TestComputeAssignment(t *testing.T) {
	ctx := models.OrderContext{
		OrderID:            "ORD_1",
		AvailableExecs:     3,
		ActiveOrdersInZone: 8,
		TimeOfDay:          13.0,
	}

	got := eta.ComputeAssignment(ctx)
	if got != 9.0 {
		t.Fatalf("expected 9.0, got %.2f", got)
	}
}

func TestComputeFirstMileFloor(t *testing.T) {
	ctx := models.OrderContext{
		OrderID:        "ORD_2",
		ExecDistanceKm: 0.1,
		TrafficFactor:  1.0,
	}

	got := eta.ComputeFirstMile(ctx)
	if got != 2.0 {
		t.Fatalf("expected 2.0, got %.2f", got)
	}
}

func TestComputeWaitTimeFloor(t *testing.T) {
	ctx := models.OrderContext{
		OrderID:        "ORD_3",
		AvgPrepTimeMin: 1.0,
		QueueDepth:     0,
		StressSignal:   0.0,
	}

	got := eta.ComputeWaitTime(ctx)
	if got != 5.0 {
		t.Fatalf("expected 5.0, got %.2f", got)
	}
}

func TestComputeLastMileFloor(t *testing.T) {
	ctx := models.OrderContext{
		OrderID:            "ORD_4",
		DeliveryDistanceKm: 0.2,
		TrafficFactor:      1.0,
	}

	got := eta.ComputeLastMile(ctx)
	if got != 3.0 {
		t.Fatalf("expected 3.0, got %.2f", got)
	}
}

func TestStitch(t *testing.T) {
	ctx := sampleOrderContext()

	got := eta.Stitch(ctx)
	if got.Total != 63.0 {
		t.Fatalf("expected total 63.0, got %.2f", got.Total)
	}
}

func TestDetectBumpNoBump(t *testing.T) {
	ctx := sampleOrderContext()
	original := eta.Stitch(ctx)
	signals := models.UpdatedSignals{
		NewTrafficFactor: 1.9,
		NewStressSignal:  0.72,
	}

	got := eta.DetectBump(ctx, original, signals)
	if got != nil {
		t.Fatalf("expected nil bump event, got %+v", got)
	}
}

func TestDetectBumpTriggered(t *testing.T) {
	ctx := sampleOrderContext()
	original := eta.Stitch(ctx)
	signals := models.UpdatedSignals{
		NewTrafficFactor: 2.4,
		NewStressSignal:  0.95,
	}

	got := eta.DetectBump(ctx, original, signals)
	if got == nil {
		t.Fatal("expected bump event, got nil")
	}
	if got.Delta <= 5.0 {
		t.Fatalf("expected delta greater than 5, got %.2f", got.Delta)
	}
	if got.OriginalETA != original.Total {
		t.Fatalf("expected original eta %.2f, got %.2f", original.Total, got.OriginalETA)
	}
}

func TestDetectBumpKeepsLockedLegs(t *testing.T) {
	ctx := sampleOrderContext()
	original := eta.Stitch(ctx)
	updated := ctx
	updated.TrafficFactor = 2.4
	updated.StressSignal = 0.95

	newWait := eta.ComputeWaitTime(updated)
	newLast := eta.ComputeLastMile(updated)
	newTotal := math.Ceil(original.Assignment + original.FirstMile + newWait + newLast)
	if newTotal <= original.Total {
		t.Fatalf("expected new total to be larger than original total")
	}
	if original.Assignment != eta.ComputeAssignment(ctx) {
		t.Fatalf("expected assignment to remain locked")
	}
	if original.FirstMile != eta.ComputeFirstMile(ctx) {
		t.Fatalf("expected first mile to remain locked")
	}
}

func TestETAHandler(t *testing.T) {
	body := `{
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
	}`

	req := httptest.NewRequest(http.MethodPost, "/eta", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.ETAHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var breakdown models.ETABreakdown
	if err := json.Unmarshal(rec.Body.Bytes(), &breakdown); err != nil {
		t.Fatalf("expected valid json response: %v", err)
	}
	if breakdown.OrderID != "ORD_8821" {
		t.Fatalf("expected order id ORD_8821, got %s", breakdown.OrderID)
	}
}

func TestBumpHandlerNoBump(t *testing.T) {
	body := `{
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
			"new_traffic_factor": 1.9,
			"new_stress_signal": 0.72
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/eta/bump", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.BumpHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"bump":false}` {
		t.Fatalf("expected no-bump response, got %s", rec.Body.String())
	}
}

func TestBumpHandlerTriggered(t *testing.T) {
	body := `{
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
	}`

	req := httptest.NewRequest(http.MethodPost, "/eta/bump", strings.NewReader(body))
	rec := httptest.NewRecorder()

	api.BumpHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var bump models.BumpEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &bump); err != nil {
		t.Fatalf("expected valid json response: %v", err)
	}
	if bump.Delta <= 5.0 {
		t.Fatalf("expected delta greater than 5, got %.2f", bump.Delta)
	}
}

func sampleOrderContext() models.OrderContext {
	return models.OrderContext{
		OrderID:            "ORD_8821",
		AvailableExecs:     3,
		ActiveOrdersInZone: 8,
		TimeOfDay:          13.0,
		ExecDistanceKm:     1.4,
		TrafficFactor:      1.8,
		AvgPrepTimeMin:     12.0,
		QueueDepth:         6,
		StressSignal:       0.7,
		DeliveryDistanceKm: 2.1,
		HasJunctionPenalty: true,
	}
}

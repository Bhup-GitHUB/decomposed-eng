package eta

import (
	"fmt"

	"eta-engine/internal/models"
)

func ComputeLastMile(ctx models.OrderContext) float64 {
	avgSpeedKmph := 20.0
	junctionPenalty := 0.0
	if ctx.HasJunctionPenalty {
		junctionPenalty = 8.0
	}

	time := (ctx.DeliveryDistanceKm / avgSpeedKmph) * 60.0 * ctx.TrafficFactor
	time += junctionPenalty
	if time < 3.0 {
		time = 3.0
	}

	fmt.Printf("last_mile: order=%s distance=%.2f traffic=%.2f junction=%.2f result=%.2f\n", ctx.OrderID, ctx.DeliveryDistanceKm, ctx.TrafficFactor, junctionPenalty, time)
	return time
}

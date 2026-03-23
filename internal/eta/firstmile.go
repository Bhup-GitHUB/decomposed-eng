package eta

import (
	"fmt"

	"eta-engine/internal/models"
)

func ComputeFirstMile(ctx models.OrderContext) float64 {
	avgSpeedKmph := 20.0
	time := (ctx.ExecDistanceKm / avgSpeedKmph) * 60.0 * ctx.TrafficFactor
	if time < 2.0 {
		time = 2.0
	}

	fmt.Printf("first_mile: order=%s distance=%.2f traffic=%.2f result=%.2f\n", ctx.OrderID, ctx.ExecDistanceKm, ctx.TrafficFactor, time)
	return time
}

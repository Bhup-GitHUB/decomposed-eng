package eta

import (
	"fmt"

	"eta-engine/internal/models"
)

func ComputeAssignment(ctx models.OrderContext) float64 {
	base := 3.0

	if ctx.ActiveOrdersInZone > 0 {
		supplyRatio := float64(ctx.AvailableExecs) / float64(ctx.ActiveOrdersInZone)
		fmt.Printf("assignment: order=%s supply_ratio=%.2f\n", ctx.OrderID, supplyRatio)

		switch {
		case supplyRatio < 0.5:
			base += 4.0
		case supplyRatio < 1.0:
			base += 2.0
		}
	} else {
		fmt.Printf("assignment: order=%s active_orders_in_zone is %d, skipping supply penalty\n", ctx.OrderID, ctx.ActiveOrdersInZone)
	}

	if isPeakHour(ctx.TimeOfDay) {
		base += 2.0
	}

	if base < 1.0 {
		return 1.0
	}

	fmt.Printf("assignment: order=%s result=%.2f\n", ctx.OrderID, base)
	return base
}

func isPeakHour(timeOfDay float64) bool {
	return (timeOfDay >= 12.0 && timeOfDay <= 14.0) || (timeOfDay >= 19.0 && timeOfDay <= 21.0)
}

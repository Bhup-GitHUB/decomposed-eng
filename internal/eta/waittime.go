package eta

import (
	"fmt"

	"eta-engine/internal/models"
)

func ComputeWaitTime(ctx models.OrderContext) float64 {
	wait := ctx.AvgPrepTimeMin + float64(ctx.QueueDepth)*1.5 + ctx.StressSignal*8.0
	if wait < 5.0 {
		wait = 5.0
	}

	fmt.Printf("wait_time: order=%s prep=%.2f queue=%d stress=%.2f result=%.2f\n", ctx.OrderID, ctx.AvgPrepTimeMin, ctx.QueueDepth, ctx.StressSignal, wait)
	return wait
}

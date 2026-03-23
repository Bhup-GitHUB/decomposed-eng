package eta

import (
	"fmt"
	"math"

	"eta-engine/internal/models"
)

func Stitch(ctx models.OrderContext) models.ETABreakdown {
	a := ComputeAssignment(ctx)
	fm := ComputeFirstMile(ctx)
	wt := ComputeWaitTime(ctx)
	lm := ComputeLastMile(ctx)
	total := math.Ceil(a + fm + wt + lm)

	fmt.Printf("stitch: order=%s assignment=%.2f first_mile=%.2f wait_time=%.2f last_mile=%.2f total=%.2f\n", ctx.OrderID, a, fm, wt, lm, total)

	return models.ETABreakdown{
		OrderID:    ctx.OrderID,
		Assignment: a,
		FirstMile:  fm,
		WaitTime:   wt,
		LastMile:   lm,
		Total:      total,
	}
}

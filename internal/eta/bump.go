package eta

import (
	"fmt"
	"math"

	"eta-engine/internal/models"
)

func DetectBump(ctx models.OrderContext, original models.ETABreakdown, signals models.UpdatedSignals) *models.BumpEvent {
	updatedCtx := ctx
	updatedCtx.TrafficFactor = signals.NewTrafficFactor
	updatedCtx.StressSignal = signals.NewStressSignal

	newWait := ComputeWaitTime(updatedCtx)
	newLast := ComputeLastMile(updatedCtx)
	newTotal := math.Ceil(original.Assignment + original.FirstMile + newWait + newLast)
	delta := newTotal - original.Total

	waitDelta := math.Abs(newWait - original.WaitTime)
	lastDelta := math.Abs(newLast - original.LastMile)

	fmt.Printf("bump_check: order=%s original_total=%.2f revised_total=%.2f delta=%.2f\n", ctx.OrderID, original.Total, newTotal, delta)

	if delta <= 5.0 {
		fmt.Printf("bump_check: order=%s no bump triggered\n", ctx.OrderID)
		return nil
	}

	triggerLeg := "last_mile"
	triggerReason := "traffic_divergence"
	if waitDelta > lastDelta {
		triggerLeg = "wait_time"
		triggerReason = "restaurant_stress_spike"
	}

	fmt.Printf("bump_check: order=%s bump triggered on %s because %s\n", ctx.OrderID, triggerLeg, triggerReason)

	return &models.BumpEvent{
		OrderID:       ctx.OrderID,
		OriginalETA:   original.Total,
		RevisedETA:    newTotal,
		Delta:         delta,
		TriggerLeg:    triggerLeg,
		TriggerReason: triggerReason,
	}
}

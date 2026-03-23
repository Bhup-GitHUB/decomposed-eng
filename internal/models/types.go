package models

type OrderContext struct {
	OrderID            string  `json:"order_id"`
	AvailableExecs     int     `json:"available_execs"`
	ActiveOrdersInZone int     `json:"active_orders_in_zone"`
	TimeOfDay          float64 `json:"time_of_day"`
	ExecDistanceKm     float64 `json:"exec_distance_km"`
	TrafficFactor      float64 `json:"traffic_factor"`
	AvgPrepTimeMin     float64 `json:"avg_prep_time_min"`
	QueueDepth         int     `json:"queue_depth"`
	StressSignal       float64 `json:"stress_signal"`
	DeliveryDistanceKm float64 `json:"delivery_distance_km"`
	HasJunctionPenalty bool    `json:"has_junction_penalty"`
}

type ETABreakdown struct {
	OrderID    string  `json:"order_id"`
	Assignment float64 `json:"assignment"`
	FirstMile  float64 `json:"first_mile"`
	WaitTime   float64 `json:"wait_time"`
	LastMile   float64 `json:"last_mile"`
	Total      float64 `json:"total"`
}

type BumpEvent struct {
	OrderID       string  `json:"order_id"`
	OriginalETA   float64 `json:"original_eta"`
	RevisedETA    float64 `json:"revised_eta"`
	Delta         float64 `json:"delta"`
	TriggerLeg    string  `json:"trigger_leg"`
	TriggerReason string  `json:"trigger_reason"`
}

type UpdatedSignals struct {
	NewTrafficFactor float64 `json:"new_traffic_factor"`
	NewStressSignal  float64 `json:"new_stress_signal"`
}

type BumpRequest struct {
	OrderContext   OrderContext   `json:"order_context"`
	OriginalETA    ETABreakdown   `json:"original_eta"`
	UpdatedSignals UpdatedSignals `json:"updated_signals"`
}

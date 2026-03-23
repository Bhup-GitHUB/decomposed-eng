package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"eta-engine/internal/eta"
	"eta-engine/internal/models"
)

func ETAHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("api: hit %s %s\n", r.Method, r.URL.Path)
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var ctx models.OrderContext
	if err := json.NewDecoder(r.Body).Decode(&ctx); err != nil {
		fmt.Printf("api: failed to decode /eta payload: %v\n", err)
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	fmt.Printf("api: decoded /eta payload for order=%s\n", ctx.OrderID)
	breakdown := eta.Stitch(ctx)
	writeJSON(w, http.StatusOK, breakdown)
}

func BumpHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("api: hit %s %s\n", r.Method, r.URL.Path)
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.BumpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Printf("api: failed to decode /eta/bump payload: %v\n", err)
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	fmt.Printf("api: decoded /eta/bump payload for order=%s\n", req.OrderContext.OrderID)
	bump := eta.DetectBump(req.OrderContext, req.OriginalETA, req.UpdatedSignals)
	if bump == nil {
		writeJSON(w, http.StatusOK, map[string]bool{"bump": false})
		return
	}

	writeJSON(w, http.StatusOK, bump)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		fmt.Printf("api: failed to write response: %v\n", err)
	}
}

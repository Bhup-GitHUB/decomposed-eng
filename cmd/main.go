package main

import (
	"fmt"
	"net/http"

	"eta-engine/internal/api"
)

func main() {
	http.HandleFunc("/eta", api.ETAHandler)
	http.HandleFunc("/eta/bump", api.BumpHandler)

	fmt.Println("eta-engine starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("server stopped: %v\n", err)
	}
}

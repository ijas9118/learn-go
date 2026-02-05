package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func successHandler(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(http.StatusOK)

	/** For production code, Go prefers structs over maps */
	// responseData := map[string]any{
	// 	"success":   true,
	// 	"message":   "JSON response encoded",
	// 	"timestamp": time.Now(),
	// }

	type SuccessResponse struct {
		Success   bool      `json:"success"`
		Message   string    `json:"message"`
		Timestamp time.Time `json:"timestamp"`
	}

	responseData := SuccessResponse{
		Success:   true,
		Message:   "JSON response encoded",
		Timestamp: time.Now(),
	}

	json.NewEncoder(res).Encode(responseData)
}

func main() {
	http.HandleFunc("/ok", successHandler)

	log.Println("Server running on http://localhost:3000")

	err := http.ListenAndServe(":3000", nil)

	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

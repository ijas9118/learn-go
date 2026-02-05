package main

import (
	"fmt"
	"log"
	"net/http"
)

func writeJSON(res http.ResponseWriter, status int, body string) {
	res.Header().Set("Content-type", "application/json")
	res.WriteHeader(status)
	res.Write([]byte(body))
}

func rootHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		// http.Error(res, "Only GET method is allowed!", http.StatusMethodNotAllowed)

		// res.Header().Set("Content-type", "application/json")
		// res.WriteHeader(http.StatusMethodNotAllowed)
		// res.Write([]byte(`{"status": "Failed", "error": "Only GET method is allowed!"}`))

		writeJSON(
			res,
			http.StatusMethodNotAllowed,
			`{"status": "Failed", "error": "Only GET method is allowed!"}`,
		)
		return
	}

	writeJSON(
		res,
		http.StatusOK,
		`{"status": "success", "message": "Hello from GO net/http server!"}`,
	)
}

func helloHandler(res http.ResponseWriter, req *http.Request) {
	name := req.URL.Query().Get("name")

	if name == "" {
		name = "Guest"
	}

	writeJSON(
		res,
		http.StatusOK,
		fmt.Sprintf(`{"status": "success", "message": "Hello %s!"}`, name),
	)
}

func main() {
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/hello", helloHandler)

	log.Println("Server running on http://localhost:3000")

	err := http.ListenAndServe("localhost:3000", nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}

}

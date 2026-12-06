package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

const service = "config-agent-cn580005"

func info() map[string]string {
	return map[string]string{"service": service, "tech": "go", "networkCode": "CN580005", "version": "1.0.0"}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(info())
	})
	log.Printf("%s listening on %s", service, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

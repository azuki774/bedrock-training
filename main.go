package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/valkey-io/valkey-go"
)

type healthResponse struct {
	Status string `json:"status"`
	Valkey string `json:"valkey"`
	Error  string `json:"error,omitempty"`
}

func main() {
	addr := envOr("VALKEY_ADDR", "127.0.0.1:6379")
	port := envOr("PORT", "8080")

	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: []string{addr}})
	if err != nil {
		log.Fatalf("valkey client: %v", err)
	}
	defer client.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(client))

	log.Printf("listening on :%s (valkey %s)", port, addr)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func health(client valkey.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		res := healthResponse{Status: "ok", Valkey: "connected"}
		code := http.StatusOK
		if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
			res = healthResponse{Status: "degraded", Valkey: "disconnected", Error: err.Error()}
			code = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(res)
	}
}

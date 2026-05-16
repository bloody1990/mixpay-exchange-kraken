package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

func main() {
	key := os.Getenv("MIXPAY_SERVICE_KEY")
	if key == "" {
		key = "dev-exchange-kraken-key"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]string{"status": "healthy", "service": "mixpay-exchange-kraken"})
	})
	mux.HandleFunc("/v1/transfers", transfer("kraken", "KRK"))
	mux.HandleFunc("/v1/convert", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]string{"provider": "kraken", "status": "quoted"})
	})
	mux.HandleFunc("/v1/balances/", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, []map[string]string{{"asset": "USDT", "free": "8200"}})
	})
	mux.HandleFunc("/internal/v1/credentials/validate", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, map[string]bool{"valid": true})
	})
	log.Fatal((&http.Server{Addr: ":8080", Handler: auth(key, mux), ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}

func transfer(provider, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ref := prefix + "-" + strings.ToUpper(uuid.New().String()[:8])
		jsonResp(w, map[string]string{"status": "submitted", "externalRef": ref, "provider": provider})
	}
}

func auth(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.Header.Get("X-MixPay-Service-Key") == key {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, "unauthorized", 401)
	})
}

func jsonResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(v)
}

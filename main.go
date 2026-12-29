package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// set at build time: -ldflags "-X main.version=v0.1.N"
var version = "dev"

var (
	requestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests by status code",
		},
		[]string{"code"},
	)
	requestDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "HTTP request latency in seconds",
		},
	)
)

func errorRate() float64 {
	v, err := strconv.ParseFloat(os.Getenv("ERROR_RATE"), 64)
	if err != nil {
		return 0
	}
	return v
}

func latencyDelay() time.Duration {
	v, err := strconv.Atoi(os.Getenv("LATENCY_MS"))
	if err != nil {
		return 0
	}
	return time.Duration(v) * time.Millisecond
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if d := latencyDelay(); d > 0 {
		time.Sleep(d)
	}

	code := http.StatusOK
	if rand.Float64() < errorRate() {
		code = http.StatusInternalServerError
	}

	pod, err := os.Hostname()
	if err != nil {
		pod = "unknown"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{
		"version": version,
		"pod":     pod,
		"message": "deployed with GitOps",
	}); err != nil {
		log.Printf("write response: %v", err)
	}

	requestDuration.Observe(time.Since(start).Seconds())
	requestsTotal.WithLabelValues(strconv.Itoa(code)).Inc()
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprintln(w, "ok"); err != nil {
		log.Printf("write healthz: %v", err)
	}
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/healthz", healthzHandler)
	mux.Handle("/metrics", promhttp.Handler())
	return mux
}

func main() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: newMux(),
	}

	go func() {
		log.Printf("demo-app %s listening on :8080", version)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	log.Println("shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("shutdown complete")
}

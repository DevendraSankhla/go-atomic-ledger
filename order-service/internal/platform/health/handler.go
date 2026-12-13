package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Checker interface {
	HealthName() string
	CheckHealth(ctx context.Context) error
}

type HTTPHandler struct {
	checkers []Checker
	timeout  time.Duration
	draining atomic.Bool
}

func NewHealthHandler(checker ...Checker) *HTTPHandler {
	return &HTTPHandler{
		checkers: checker,
		timeout:  2 * time.Second,
	}
}

func (h *HTTPHandler) MarkDraining() {
	h.draining.Store(true)
}

func (h *HTTPHandler) Livez(w http.ResponseWriter, r *http.Request) {
	data, err := json.Marshal(h.checkers)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (h *HTTPHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	if h.draining.Load() {
		http.Error(w, "Draining", http.StatusServiceUnavailable)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), h.timeout)
	defer cancel()

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		details = make(map[string]string, len(h.checkers))
		healthy = true
	)

	for _, checker := range h.checkers {
		wg.Add(1)
		go func(c Checker) {
			defer wg.Done()
			err := c.CheckHealth(ctx)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				details[c.HealthName()] = "DOWN"
				healthy = false
			} else {
				details[c.HealthName()] = "UP"
			}
		}(checker)
	}
	wg.Wait()

	data, err := json.Marshal(details)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !healthy {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write(data)
	}
}

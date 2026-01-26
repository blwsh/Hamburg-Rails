package metrics

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// Metrics defines methods to track various application metrics.
type Metrics interface {
	IncRequests()
	GetRequests() uint64
	IncGraphUpdates()
	GetGraphUpdates() uint64
}

// Registry holds counters for various metrics.
type Registry struct {
	requestCounter     uint64
	graphUpdateCounter uint64
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) IncRequests() {
	atomic.AddUint64(&r.requestCounter, 1)
}

func (r *Registry) GetRequests() uint64 {
	return atomic.LoadUint64(&r.requestCounter)
}

func (r *Registry) IncGraphUpdates() {
	atomic.AddUint64(&r.graphUpdateCounter, 1)
}

func (r *Registry) GetGraphUpdates() uint64 {
	return atomic.LoadUint64(&r.graphUpdateCounter)
}

type Response struct {
	HTTPRequests uint64 `json:"http_requests_total"`
	GraphUpdates uint64 `json:"graph_updates_total"`
}

func (r *Registry) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	response := Response{
		HTTPRequests: r.GetRequests(),
		GraphUpdates: r.GetGraphUpdates(),
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// IncRequestsMiddleware is an HTTP middleware that increments the request counter.
func IncRequestsMiddleware(m *Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			m.IncRequests()
			next.ServeHTTP(w, r)
		})
	}
}

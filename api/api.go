package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type ServiceStatus struct {
    URL        string        `json:"url"`
    StatusCode int           `json:"status_code"`
    Duration   time.Duration `json:"duration_ms"`
    Error      string        `json:"error,omitempty"`
    CheckedAt  time.Time     `json:"checked_at"`
}

type Store struct {
    mu       sync.RWMutex
    statuses map[string]ServiceStatus
}

func NewStore() *Store {
    return &Store{
        statuses: make(map[string]ServiceStatus),
    }
}

func (s *Store) Update(status ServiceStatus) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.statuses[status.URL] = status
}

func (s *Store) GetAll() []ServiceStatus {
    s.mu.RLock()
    defer s.mu.RUnlock()

    result := make([]ServiceStatus, 0, len(s.statuses))
    for _, v := range s.statuses {
        result = append(result, v)
    }
    return result
}

func (s *Store) Start(port string) {
    http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(s.GetAll())
    })

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    })

    http.ListenAndServe(":"+port, nil)
}
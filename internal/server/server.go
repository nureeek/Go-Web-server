package server

import (
	"Assignment2/internal/model"
	"Assignment2/internal/store"
	"Assignment2/internal/worker"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Server struct {
	store        *store.Store[string, string]
	worker       *worker.Worker
	requests     int
	requestsMu   sync.RWMutex
	startTime    time.Time
	shutdownChan chan struct{}
}

func NewServer() *Server {
	s := &Server{
		store:        store.NewStore[string, string](),
		worker:       worker.NewWorker(),
		startTime:    time.Now(),
		shutdownChan: make(chan struct{}),
	}

	s.worker.Start()
	go s.updateWorkerStats()

	return s
}

func (s *Server) updateWorkerStats() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.worker.UpdateStats(model.ServerState{
				Requests: s.getRequestCount(),
				Keys:     s.store.Count(),
			})
		case <-s.shutdownChan:
			return
		}
	}
}

func (s *Server) incrementRequestCount() {
	s.requestsMu.Lock()
	defer s.requestsMu.Unlock()
	s.requests++
}

func (s *Server) getRequestCount() int {
	s.requestsMu.RLock()
	defer s.requestsMu.RUnlock()
	return s.requests
}

func (s *Server) getUptime() time.Duration {
	return time.Since(s.startTime)
}

func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount()

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var kv model.KeyValue
	if err := json.NewDecoder(r.Body).Decode(&kv); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if kv.Key == "" || kv.Value == "" {
		http.Error(w, "Key and value must not be empty", http.StatusBadRequest)
		return
	}

	s.store.Set(kv.Key, kv.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(kv)
}

func (s *Server) handleGetAllData(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount()

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data := s.store.Snapshot()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *Server) handleGetData(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount()

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/data/")
	if path == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	value, exists := s.store.Get(path)
	if !exists {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}

	response := model.KeyValue{
		Key:   path,
		Value: value,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleDeleteData(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount()

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/data/")
	if path == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	deleted := s.store.Delete(path)
	if !deleted {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Deleted successfully"})
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount()

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := model.Stats{
		Requests:      s.getRequestCount(),
		Keys:          s.store.Count(),
		UptimeSeconds: s.getUptime() / time.Second,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /data", s.handlePostData)
	mux.HandleFunc("GET /data", s.handleGetAllData)
	mux.HandleFunc("GET /data/", s.handleGetData)
	mux.HandleFunc("DELETE /data/", s.handleDeleteData)
	mux.HandleFunc("GET /stats", s.handleGetStats)
}

func (s *Server) Stop() {
	close(s.shutdownChan)
	s.worker.Stop()
}

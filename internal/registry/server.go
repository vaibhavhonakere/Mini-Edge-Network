package registry

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/vaibhav/netmesh/internal/model"
)

type nodeRecord struct {
	info model.WorkerInfo
}

type Server struct {
	mu               sync.RWMutex
	nodes            map[string]nodeRecord
	heartbeatTimeout time.Duration
}

func NewServer(heartbeatTimeout time.Duration) *Server {
	return &Server{
		nodes:            make(map[string]nodeRecord),
		heartbeatTimeout: heartbeatTimeout,
	}
}

func (s *Server) StartReaper(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			s.reap()
		}
	}()
}

func (s *Server) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.WorkerID == "" || req.Address == "" {
		http.Error(w, "worker_id and address are required", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	s.mu.Lock()
	s.nodes[req.WorkerID] = nodeRecord{info: model.WorkerInfo{
		WorkerID:      req.WorkerID,
		Address:       req.Address,
		Zone:          req.Zone,
		Subnet:        req.Subnet,
		VLAN:          req.VLAN,
		Healthy:       true,
		LastHeartbeat: now,
	}}
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, model.RegisterResponse{OK: true})
}

func (s *Server) HandleHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.WorkerID == "" {
		http.Error(w, "worker_id is required", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	node, ok := s.nodes[req.WorkerID]
	if ok {
		node.info.LastHeartbeat = time.Now().UTC()
		node.info.Healthy = true
		s.nodes[req.WorkerID] = node
	}
	s.mu.Unlock()

	if !ok {
		http.Error(w, "unknown worker", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, model.HeartbeatResponse{OK: true})
}

func (s *Server) HandleListWorkers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	healthyOnly, err := parseBoolQuery(r, "healthy")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := model.ListWorkersResponse{Workers: s.listWorkers(healthyOnly)}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) listWorkers(healthyOnly bool) []model.WorkerInfo {
	now := time.Now().UTC()
	s.mu.RLock()
	defer s.mu.RUnlock()

	workers := make([]model.WorkerInfo, 0, len(s.nodes))
	for _, node := range s.nodes {
		worker := node.info
		worker.Healthy = now.Sub(worker.LastHeartbeat) <= s.heartbeatTimeout
		if healthyOnly && !worker.Healthy {
			continue
		}
		workers = append(workers, worker)
	}
	return workers
}

func (s *Server) reap() {
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, node := range s.nodes {
		node.info.Healthy = now.Sub(node.info.LastHeartbeat) <= s.heartbeatTimeout
		s.nodes[id] = node
	}
}

func parseBoolQuery(r *http.Request, key string) (bool, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return false, nil
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return false, errors.New("invalid query param: " + key)
	}
	return parsed, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/vaibhav/netmesh/internal/model"
)

type Server struct {
	registryURL string
	rrCounter   uint64
	client      *http.Client
}

func NewServer(registryURL string) *Server {
	return &Server{
		registryURL: registryURL,
		client:      &http.Client{Timeout: 5 * time.Second},
	}
}

func (s *Server) HandleRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req model.ProcessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	workers, err := s.fetchHealthyWorkers()
	if err != nil {
		http.Error(w, "failed to fetch workers: "+err.Error(), http.StatusBadGateway)
		return
	}
	if len(workers) == 0 {
		http.Error(w, "no healthy workers", http.StatusServiceUnavailable)
		return
	}

	selected := workers[int(atomic.AddUint64(&s.rrCounter, 1)-1)%len(workers)]
	resp, err := s.forward(selected.Address, req)
	if err != nil {
		http.Error(w, "worker request failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) fetchHealthyWorkers() ([]model.WorkerInfo, error) {
	resp, err := s.client.Get(s.registryURL + "/workers?healthy=true")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(http.StatusText(resp.StatusCode))
	}

	var workersResp model.ListWorkersResponse
	if err := json.NewDecoder(resp.Body).Decode(&workersResp); err != nil {
		return nil, err
	}
	return workersResp.Workers, nil
}

func (s *Server) forward(workerAddr string, req model.ProcessRequest) (model.ProcessResponse, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return model.ProcessResponse{}, err
	}

	resp, err := s.client.Post(workerAddr+"/process", "application/json", bytes.NewReader(payload))
	if err != nil {
		return model.ProcessResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return model.ProcessResponse{}, errors.New(http.StatusText(resp.StatusCode))
	}

	var workerResp model.ProcessResponse
	if err := json.NewDecoder(resp.Body).Decode(&workerResp); err != nil {
		return model.ProcessResponse{}, err
	}
	return workerResp, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

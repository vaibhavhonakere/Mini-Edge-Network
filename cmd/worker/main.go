package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/vaibhav/netmesh/internal/model"
	"github.com/vaibhav/netmesh/internal/worker"
	"github.com/vaibhav/netmesh/pkg/config"
)

func main() {
	workerID := config.GetString("WORKER_ID", "worker-1")
	workerAddr := config.GetString("WORKER_ADDR", ":7101")
	workerAdvertiseAddr := config.GetString("WORKER_ADVERTISE_ADDR", "http://localhost:7101")
	registryAddr := config.GetString("REGISTRY_URL", "http://localhost:7001")
	zone := config.GetString("WORKER_ZONE", "us-west-1a")
	subnet := config.GetString("WORKER_SUBNET", "10.0.1.0/24")
	vlan, err := config.GetInt("WORKER_VLAN", 10)
	if err != nil {
		log.Fatal(err)
	}

	registerURL := registryAddr + "/register"
	heartbeatURL := registryAddr + "/heartbeat"

	regReq := model.RegisterRequest{
		WorkerID: workerID,
		Address:  workerAdvertiseAddr,
		Zone:     zone,
		Subnet:   subnet,
		VLAN:     vlan,
	}
	if err := registerWithRetry(registerURL, regReq, 10, time.Second); err != nil {
		log.Fatalf("register worker: %v", err)
	}

	go heartbeatLoop(heartbeatURL, workerID, 3*time.Second)

	srv := worker.NewServer(workerID)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.HandleHealth)
	mux.HandleFunc("/process", srv.HandleProcess)

	log.Printf("worker %s listening on %s", workerID, workerAddr)
	if err := http.ListenAndServe(workerAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func register(url string, req model.RegisterRequest) error {
	payload, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &httpError{statusCode: resp.StatusCode}
	}
	return nil
}

func registerWithRetry(url string, req model.RegisterRequest, attempts int, delay time.Duration) error {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		lastErr = register(url, req)
		if lastErr == nil {
			return nil
		}
		log.Printf("register attempt %d/%d failed: %v", i, attempts, lastErr)
		time.Sleep(delay)
	}
	return lastErr
}

func heartbeatLoop(url, workerID string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		req := model.HeartbeatRequest{WorkerID: workerID}
		payload, err := json.Marshal(req)
		if err != nil {
			log.Printf("marshal heartbeat: %v", err)
			continue
		}

		resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
		if err != nil {
			log.Printf("heartbeat failed: %v", err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			log.Printf("heartbeat non-200 status: %d", resp.StatusCode)
		}
	}
}

type httpError struct {
	statusCode int
}

func (e *httpError) Error() string {
	return "unexpected status from registry: " + http.StatusText(e.statusCode)
}

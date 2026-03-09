package main

import (
	"log"
	"net/http"
	"time"

	"github.com/vaibhav/netmesh/internal/registry"
	"github.com/vaibhav/netmesh/pkg/config"
)

func main() {
	addr := config.GetString("REGISTRY_ADDR", ":7001")
	timeoutSeconds, err := config.GetInt("REGISTRY_HEARTBEAT_TIMEOUT_SECONDS", 10)
	if err != nil {
		log.Fatal(err)
	}

	srv := registry.NewServer(time.Duration(timeoutSeconds) * time.Second)
	srv.StartReaper(2 * time.Second)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", srv.HandleRegister)
	mux.HandleFunc("/heartbeat", srv.HandleHeartbeat)
	mux.HandleFunc("/workers", srv.HandleListWorkers)

	log.Printf("registry listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

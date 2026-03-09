package main

import (
	"log"
	"net/http"

	"github.com/vaibhav/netmesh/internal/gateway"
	"github.com/vaibhav/netmesh/pkg/config"
)

func main() {
	addr := config.GetString("GATEWAY_ADDR", ":7201")
	registryURL := config.GetString("REGISTRY_URL", "http://localhost:7001")

	srv := gateway.NewServer(registryURL)
	mux := http.NewServeMux()
	mux.HandleFunc("/route", srv.HandleRoute)

	log.Printf("gateway listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

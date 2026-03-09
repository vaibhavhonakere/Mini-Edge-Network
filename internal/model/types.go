package model

import "time"

type RegisterRequest struct {
	WorkerID string `json:"worker_id"`
	Address  string `json:"address"`
	Zone     string `json:"zone"`
	Subnet   string `json:"subnet"`
	VLAN     int    `json:"vlan"`
}

type RegisterResponse struct {
	OK bool `json:"ok"`
}

type HeartbeatRequest struct {
	WorkerID string `json:"worker_id"`
}

type HeartbeatResponse struct {
	OK bool `json:"ok"`
}

type WorkerInfo struct {
	WorkerID      string    `json:"worker_id"`
	Address       string    `json:"address"`
	Zone          string    `json:"zone"`
	Subnet        string    `json:"subnet"`
	VLAN          int       `json:"vlan"`
	Healthy       bool      `json:"healthy"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

type ListWorkersResponse struct {
	Workers []WorkerInfo `json:"workers"`
}

type ProcessRequest struct {
	RequestID string `json:"request_id"`
	Key       string `json:"key"`
	Payload   string `json:"payload"`
}

type ProcessResponse struct {
	WorkerID string `json:"worker_id"`
	Result   string `json:"result"`
}

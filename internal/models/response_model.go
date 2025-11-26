package models

type Response struct {
	Result         any    `json:"result,omitempty"`
	Replica        string `json:"replica,omitempty"`
	ReplicaLatency int64  `json:"replica_latency,omitempty"`
	Cached         bool   `json:"cached,omitempty"`
	Error          string `json:"error,omitempty"`
}

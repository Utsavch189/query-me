package models

type Cluster struct {
	Replicas []*Replica
	Counter  int64
}

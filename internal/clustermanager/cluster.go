package clustermanager

import (
	"math"
	"sync/atomic"

	"github.com/Utsavch189/QueryMe/internal/models"
)

func GetLowestLatencyReplica(c *models.Cluster) *models.Replica {
	var best *models.Replica
	bestLatency := int64(math.MaxInt64)
	for _, r := range c.Replicas {
		lat := atomic.LoadInt64(&r.AvgLatency)
		if lat < bestLatency {
			best = r
			bestLatency = lat
		}
	}
	return best
}

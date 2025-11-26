package models

import (
	"database/sql"
	"sync/atomic"
	"time"
)

type Replica struct {
	DB         *sql.DB
	Number     int
	AvgLatency int64
	Name       string
	Path       string
}

type PrimaryDB struct {
	DB   *sql.DB
	Name string
	Path string
}

func (r *Replica) UpdateLatency(d time.Duration) {
	newLat := d.Microseconds()

	old := atomic.LoadInt64(&r.AvgLatency)
	if old == 0 {
		atomic.StoreInt64(&r.AvgLatency, newLat)
		return
	}

	smooth := (old*9 + newLat*1) / 10
	atomic.StoreInt64(&r.AvgLatency, smooth)
}

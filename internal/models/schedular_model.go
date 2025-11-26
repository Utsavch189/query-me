package models

import (
	"context"
	"time"
)

type Scheduler struct {
	HourStart int
	MinStart  int
	HourEnd   int
	MinEnd    int
	Interval  time.Duration
	Job       func(ctx context.Context) error
	Location  *time.Location
	Name      string
}

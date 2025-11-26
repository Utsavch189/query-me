package schedular

import (
	"context"
	"fmt"
	"time"

	"github.com/Utsavch189/QueryMe/config"
	"github.com/Utsavch189/QueryMe/internal/models"
)

func dailyWindow(startHour, startMin, endHour, endMin int, loc *time.Location) (time.Time, time.Time) {
	now := time.Now().In(loc)

	start := time.Date(now.Year(), now.Month(), now.Day(), startHour, startMin, 0, 0, loc)
	end := time.Date(now.Year(), now.Month(), now.Day(), endHour, endMin, 0, 0, loc)

	// if end <= start → means the window crosses midnight
	if !end.After(start) {
		end = end.Add(24 * time.Hour)
	}

	// if current time has already passed today's window → schedule tomorrow
	if now.After(end) {
		start = start.Add(24 * time.Hour)
		end = end.Add(24 * time.Hour)
	}

	return start, end
}

func Run(s *models.Scheduler, ctx context.Context) {
	go func() {
		for {
			start, end := dailyWindow(s.HourStart, s.MinStart, s.HourEnd, s.MinEnd, s.Location)
			now := time.Now().In(s.Location)

			if now.Before(start) {
				fmt.Printf("Waiting until start time %v\n", start)
				config.InfoLogger.Printf("Waiting until start time %v\n", start)
				select {
				case <-time.After(time.Until(start)):
				case <-ctx.Done():
					fmt.Println("Scheduler cancelled before start")
					config.InfoLogger.Println("Scheduler cancelled before start")
					return
				}
			} else if now.After(start) && now.Before(end) {
				fmt.Printf("Starting immediately since we're in the active window (%v - %v)\n", start, end)
				config.InfoLogger.Printf("Starting immediately since we're in the active window (%v - %v)\n", start, end)
			}

			dayCtx, cancel := context.WithCancel(ctx)
			defer cancel()

		dayLoop:
			for {
				select {
				case <-dayCtx.Done():
					fmt.Println("Day context finished (either end time or cancelled)")
					config.ErrorLogger.Println("Day context finished (either end time or cancelled)")
					break dayLoop
				default:
					if err := s.Job(ctx); err != nil {
						fmt.Printf("Job error: %v\n", err)
						config.ErrorLogger.Printf("Job error: %v\n", err)
					}
					time.Sleep(s.Interval)
				}

				if time.Now().In(s.Location).After(end) {
					break dayLoop
				}
			}

			fmt.Printf("Scheduler finished for today at %v, will resume tomorrow.\n", end)
			config.InfoLogger.Printf("Scheduler finished for today at %v, will resume tomorrow.\n", end)
		}
	}()
}

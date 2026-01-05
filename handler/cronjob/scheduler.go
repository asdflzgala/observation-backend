package cronjob

import (
	"context"
	"log"
	"time"
)

func StartScheduler() context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		RunOnce(ctx)
		for {
			select {
			case <-ctx.Done():
				log.Println("Cronjob scheduler stopped")
				return
			case <-ticker.C:
				log.Println("Cronjob tick: running worker")
				RunOnce(ctx)
			}
		}
	}()
	return cancel
}

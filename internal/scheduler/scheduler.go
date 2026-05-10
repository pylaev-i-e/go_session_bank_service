package scheduler

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
)

type autopayer interface {
	RunCreditAutopay(ctx context.Context) error
}

func StartCreditScheduler(svc autopayer, interval time.Duration) func() {
	t := time.NewTicker(interval)
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-t.C:
				if err := svc.RunCreditAutopay(context.Background()); err != nil {
					logrus.WithError(err).Error("credit scheduler failed")
				}
			case <-stop:
				t.Stop()
				return
			}
		}
	}()
	return func() { close(stop) }
}

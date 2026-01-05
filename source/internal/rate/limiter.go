package rate

import "time"

type Limiter struct {
	ticker *time.Ticker
}

func New(tps int) *Limiter {
	return &Limiter{
		ticker: time.NewTicker(time.Second / time.Duration(tps)),
	}
}

func (l *Limiter) Wait() {
	<-l.ticker.C
}

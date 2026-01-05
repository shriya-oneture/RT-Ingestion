package metrics

import (
	"log"
	"sync/atomic"
	"time"
)

type TPSLogger struct {
	name  string
	count uint64
}

func New(name string) *TPSLogger {
	l := &TPSLogger{name: name}
	go l.run()
	return l
}

func (l *TPSLogger) Inc() {
	atomic.AddUint64(&l.count, 1)
}

func (l *TPSLogger) run() {
	t := time.NewTicker(time.Second)
	for range t.C {
		n := atomic.SwapUint64(&l.count, 0)
		log.Printf("[%s] sent %d msgs/sec", l.name, n)
	}
}

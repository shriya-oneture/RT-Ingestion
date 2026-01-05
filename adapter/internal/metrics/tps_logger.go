package metrics

import (
	"log"
	"sync/atomic"
	"time"
)

type Counter struct {
	name  string
	count uint64
}

func New(name string) *Counter {
	c := &Counter{name: name}
	go c.run()
	return c
}

func (c *Counter) Inc() {
	atomic.AddUint64(&c.count, 1)
}

func (c *Counter) run() {
	t := time.NewTicker(time.Second)
	for range t.C {
		n := atomic.SwapUint64(&c.count, 0)
		log.Printf("[ADAPTER %s] TPS=%d", c.name, n)
	}
}

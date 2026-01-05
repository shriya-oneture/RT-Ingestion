package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"bse-rt/common/tlv"
	"bse-rt/source/config"
	"bse-rt/source/internal/metrics"
	"bse-rt/source/internal/sender"
	"bse-rt/source/segments"
)

func main() {
	cfg, err := config.Load("config/source.yaml")
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	var wg sync.WaitGroup

	for name, seg := range cfg.Segments {
		logger := metrics.New(name)

		perPortTPS := seg.TPS / len(seg.Ports)
		gen := segments.Get(seg.ID) // ✅ ONE TIME

		for i, port := range seg.Ports {
			wg.Add(1)

			go func(
				segmentName string,
				port int,
				portID byte,
				tps int,
				logger *metrics.TPSLogger,
			) {
				defer wg.Done()

				addr := fmt.Sprintf("127.0.0.1:%d", port)
				s, err := sender.New(addr)
				if err != nil {
					log.Fatalf("connect failed %s:%d", segmentName, port)
				}

				const batchSize = 200
				interval := time.Second / time.Duration(tps/batchSize)
				ticker := time.NewTicker(interval)
				defer ticker.Stop()

				buf := make([]byte, tlv.FrameSize)
				batch := make([]byte, 0, tlv.FrameSize*batchSize)
				var seq uint64 = 1

				for range ticker.C {
					batch = batch[:0]
					now := time.Now().UnixNano()

					for i := 0; i < batchSize; i++ {
						gen(buf, portID, &seq, now)
						batch = append(batch, buf...)
						logger.Inc()
					}

					_ = s.Send(batch)
				}
			}(name, port, byte(i+1), perPortTPS, logger)

		}
	}

	wg.Wait()
}

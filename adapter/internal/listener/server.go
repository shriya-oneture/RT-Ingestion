package listener

import (
	"fmt"
	"net"

	"bse-rt/adapter/internal/conn"
	"bse-rt/adapter/internal/producer"
	"bse-rt/adapter/internal/metrics"
)

func Start(
	port int,
	topic string,
	prod *producer.Producer,
	counter *metrics.Counter,
) {
	ln, _ := net.Listen("tcp", fmt.Sprintf(":%d", port))

	for {
		c, _ := ln.Accept()
		go conn.Handle(c, topic, prod, counter)
	}
}

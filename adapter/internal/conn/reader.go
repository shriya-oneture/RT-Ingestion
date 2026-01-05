package conn

import (
	"net"

	"bse-rt/adapter/internal/decoder"
	"bse-rt/adapter/internal/producer"
	"bse-rt/adapter/internal/metrics"
)

func Handle(
	c net.Conn,
	topic string,
	prod *producer.Producer,
	counter *metrics.Counter,
) {
	defer c.Close()

	buf := make([]byte, 4096)
	var carry []byte

	for {
		n, err := c.Read(buf)
		if err != nil {
			return
		}

		data := buf[:n]
		if len(carry) > 0 {
			data = append(carry, data...)
			carry = nil
		}

		consumed := decoder.Process(data, func(frame []byte) {
			prod.Send(topic, frame)
			counter.Inc()
		})

		if consumed < len(data) {
			carry = append(carry, data[consumed:]...)
		}
	}
}


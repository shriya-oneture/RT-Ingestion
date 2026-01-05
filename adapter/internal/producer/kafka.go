package producer

import (
	"log"
	"time"

	"github.com/IBM/sarama"
)

type Producer struct {
	async sarama.AsyncProducer
}

func New(brokers []string) *Producer {
	cfg := sarama.NewConfig()

	cfg.Producer.RequiredAcks = sarama.WaitForLocal
	cfg.Producer.Compression = sarama.CompressionLZ4
	cfg.Producer.Flush.Messages = 500
	cfg.Producer.Flush.Frequency = time.Millisecond
	cfg.Producer.Return.Errors = true

	p, err := sarama.NewAsyncProducer(brokers, cfg)
	if err != nil {
		panic(err)
	}

	go func() {
		for err := range p.Errors() {
			log.Println("kafka error:", err)
		}
	}()

	return &Producer{async: p}
}

func (p *Producer) Send(topic string, payload []byte) {
	p.async.Input() <- &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
	}
}

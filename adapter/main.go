package main

import (
	"log"

	"bse-rt/adapter/config"
	"bse-rt/adapter/internal/listener"
	"bse-rt/adapter/internal/metrics"
	"bse-rt/adapter/internal/producer"
)

func main() {
	cfg, err := config.Load("config/adapter.yaml")
	if err != nil {
		log.Fatal(err)
	}

	prod := producer.New(cfg.Kafka.Brokers)

	for port, topic := range cfg.Ports {
		counter := metrics.New(topic)
		go listener.Start(port, topic, prod, counter)
	}

	select {} // block forever
}

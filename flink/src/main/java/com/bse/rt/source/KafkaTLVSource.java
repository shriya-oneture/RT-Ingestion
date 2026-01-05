package com.bse.rt.source;

import org.apache.flink.connector.kafka.source.KafkaSource;
import org.apache.flink.connector.kafka.source.enumerator.initializer.OffsetsInitializer;

import java.util.Arrays;
import java.util.List;

public class KafkaTLVSource {

    public static KafkaSource<byte[]> create() {

        List<String> topics = Arrays.asList(
                "bse.deriv.p1",
                "bse.deriv.p2",
                "bse.deriv.p3",
                "bse.deriv.p4",
                "bse.deriv.p5",
                "bse.deriv.p6",
                "bse.equity.p1",
                "bse.equity.p2",
                "bse.equity.p3",
                "bse.equity.p4",
                "bse.cash.p1",
                "bse.commodity.p1"
        );

        return KafkaSource.<byte[]>builder()
                .setBootstrapServers("localhost:9092")
                .setTopics(topics)
                .setGroupId("flink-tlv-consumer")
                .setStartingOffsets(OffsetsInitializer.latest())
                .setValueOnlyDeserializer(new RawByteDeserializationSchema())
                .build();
    }
}

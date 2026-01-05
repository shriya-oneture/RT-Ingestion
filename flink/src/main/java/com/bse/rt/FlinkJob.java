package com.bse.rt;

import com.bse.rt.decode.TLVDecoder;
import com.bse.rt.metrics.TPSCounter;
import com.bse.rt.model.Order;
import com.bse.rt.model.Trade;
import com.bse.rt.source.KafkaTLVSource;
import com.bse.rt.util.Env;

import com.bse.rt.sink.ClickHouseOrderSink;
import com.bse.rt.sink.ClickHouseTradeSink;

import com.bse.rt.metrics.OrderLatencyMap;
import com.bse.rt.metrics.TradeLatencyMap;

import org.apache.flink.api.common.eventtime.WatermarkStrategy;
import org.apache.flink.metrics.Histogram;
import org.apache.flink.streaming.api.datastream.DataStream;
import org.apache.flink.streaming.api.environment.StreamExecutionEnvironment;

public class FlinkJob {

    public static void main(String[] args) throws Exception {

        StreamExecutionEnvironment env = Env.get();

        DataStream<byte[]> raw =
                env.fromSource(
                        KafkaTLVSource.create(),
                        WatermarkStrategy.noWatermarks(),
                        "kafka-source"
                );

        // ---- ORDER STREAM ----
        DataStream<Order> orders =
                raw.filter(buf -> TLVDecoder.messageType(buf) == TLVDecoder.TYPE_ORDER)
                   .map(TLVDecoder::decodeOrder)
                   .name("decode-order")
                   .uid("decode-order")
                   .map(new OrderLatencyMap())
                   .name("order-latency")
                   .map(new TPSCounter<>())
                   .name("order-tps");

        // ---- TRADE STREAM ----
        DataStream<Trade> trades =
                raw.filter(buf -> TLVDecoder.messageType(buf) == TLVDecoder.TYPE_TRADE)
                   .map(TLVDecoder::decodeTrade)
                   .name("decode-trade")
                   .uid("decode-trade")
                   .map(new TradeLatencyMap())
                   .name("trade-latency")
                   .map(new TPSCounter<>())
                   .name("trade-tps");

        orders.addSink(new ClickHouseOrderSink())
        .name("clickhouse-orders")
        .uid("clickhouse-orders")
        .setParallelism(1);

        trades.addSink(new ClickHouseTradeSink())
        .name("clickhouse-trades")
        .uid("clickhouse-trades")
        .setParallelism(1);


        env.execute("BSE RT PIPELINE");
    }
}

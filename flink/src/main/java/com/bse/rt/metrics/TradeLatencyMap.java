package com.bse.rt.metrics;

import com.bse.rt.model.Trade;
import org.apache.flink.api.common.functions.RichMapFunction;
import org.apache.flink.configuration.Configuration;
import org.apache.flink.metrics.Histogram;

public class TradeLatencyMap extends RichMapFunction<Trade, Trade> {

    private transient Histogram latency;

    @Override
    public void open(Configuration parameters) {
        latency = getRuntimeContext()
                .getMetricGroup()
                .histogram("latency_ns", LatencyMetric.create());
    }

    @Override
    public Trade map(Trade trade) {
        long now = System.nanoTime();
        long latencyNs = now - trade.tradeTime;
        latency.update(latencyNs);
        return trade;
    }
}

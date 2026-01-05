package com.bse.rt.metrics;

import com.bse.rt.model.Order;
import org.apache.flink.api.common.functions.RichMapFunction;
import org.apache.flink.configuration.Configuration;
import org.apache.flink.metrics.Histogram;

public class OrderLatencyMap extends RichMapFunction<Order, Order> {

    private transient Histogram latency;

    @Override
    public void open(Configuration parameters) {
        latency = getRuntimeContext()
                .getMetricGroup()
                .histogram("latency_ns", LatencyMetric.create());
    }

    @Override
    public Order map(Order order) {
        long now = System.nanoTime();
        long latencyNs = now - order.orderTime;
        latency.update(latencyNs);
        return order;
    }
}

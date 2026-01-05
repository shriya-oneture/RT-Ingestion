package com.bse.rt.metrics;

import org.apache.flink.api.common.functions.RichMapFunction;
import org.apache.flink.configuration.Configuration;
import org.apache.flink.metrics.Counter;

public class TPSCounter<T> extends RichMapFunction<T, T> {

    private transient Counter counter;

    @Override
    public void open(Configuration parameters) {
        counter = getRuntimeContext()
                .getMetricGroup()
                .counter("tps");
    }

    @Override
    public T map(T value) {
        counter.inc();
        return value;
    }
}
